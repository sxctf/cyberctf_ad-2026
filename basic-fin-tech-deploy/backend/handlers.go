package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "base_session"
	tokenCookie   = "base_token"
	sessionTTL    = 12 * time.Hour
	usernameRule  = "логин: 4–10 символов, латиница, цифры, - и _"
)

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,10}$`)
	uuidRe     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type passAttempt struct {
	n         int
	lockUntil time.Time
}

type handlers struct {
	store        *Store
	otp          *otpClient
	passMu       sync.Mutex
	passAttempts map[string]passAttempt
	userOTPMu    sync.Map
}

func (h *handlers) lockUserOTP(userID string) func() {
	v, _ := h.userOTPMu.LoadOrStore(userID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

type session struct {
	UserID string
}

func (h *handlers) health(w http.ResponseWriter, r *http.Request) {
	if err := h.store.db.Ping(); err != nil {
		writeError(w, http.StatusInternalServerError, "db")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if !usernameRe.MatchString(body.Username) {
		writeError(w, http.StatusBadRequest, usernameRule)
		return
	}
	if strings.EqualFold(body.Username, "shop") {
		writeError(w, http.StatusConflict, "такой логин уже есть")
		return
	}
	if len(body.Password) < 6 || len(body.Password) > 72 {
		writeError(w, http.StatusBadRequest, "пароль: от 6 до 72 символов")
		return
	}
	user, err := h.store.CreateUser(body.Username, body.Password)
	if errors.Is(err, ErrExists) {
		writeError(w, http.StatusConflict, "такой логин уже есть")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть счёт")
		return
	}
	h.trackUser(user.ID)
	h.writeSession(w, http.StatusCreated, user)
}

func (h *handlers) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if !usernameRe.MatchString(body.Username) {
		writeError(w, http.StatusBadRequest, usernameRule)
		return
	}
	user, hash, err := h.store.UserForLogin(body.Username)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось войти")
		return
	}
	if user.OTPLogin {
		unlock := h.lockUserOTP(user.ID)
		defer unlock()
		n, blocked, err := h.store.ReserveLoginOTPAttempt(user.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось войти")
			return
		}
		if blocked && n == 0 {
			writeError(w, http.StatusTooManyRequests, "Слишком много попыток. Попробуйте позже")
			return
		}
		code := strings.TrimSpace(body.Code)
		ok, err := h.acceptCode(user.ID, code)
		if err != nil {
			writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
			return
		}
		if !ok {
			if blocked || n >= 3 {
				writeError(w, http.StatusTooManyRequests, "Слишком много попыток. Попробуйте позже")
				return
			}
			writeError(w, http.StatusBadRequest, "Неверный код. Осталось попыток: "+strconv.Itoa(3-n))
			return
		}
		_ = h.store.ClearLoginOTPFailure(user.ID)
		h.trackUser(user.ID)
		h.writeSession(w, http.StatusOK, user)
		return
	}
	if strings.TrimSpace(body.Code) != "" && body.Password == "" {
		writeError(w, http.StatusUnauthorized, "для этого счёта вход по коду выключен")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	h.trackUser(user.ID)
	h.writeSession(w, http.StatusOK, user)
}

func (h *handlers) me(w http.ResponseWriter, r *http.Request, sess session) {
	user, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *handlers) changePassword(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	if len(body.NewPassword) < 6 || len(body.NewPassword) > 72 {
		writeError(w, http.StatusBadRequest, "пароль: от 6 до 72 символов")
		return
	}
	unlock := h.lockUserOTP(sess.UserID)
	defer unlock()
	allowed, n, locked := h.reservePasswordAttempt(sess.UserID)
	if !allowed {
		writeError(w, http.StatusTooManyRequests, "Слишком много попыток. Попробуйте позже")
		return
	}
	ok, err := h.acceptCode(sess.UserID, body.Code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		if locked || n >= 3 {
			writeError(w, http.StatusTooManyRequests, "Слишком много попыток. Попробуйте позже")
			return
		}
		writeError(w, http.StatusBadRequest, "Неверный код. Осталось попыток: "+strconv.Itoa(3-n))
		return
	}
	h.clearPasswordFailure(sess.UserID)
	if err := h.store.SetPassword(sess.UserID, body.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, "не удалось сменить пароль")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) getUser(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	user, err := h.store.UserByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть профиль")
		return
	}
	writeJSON(w, http.StatusOK, UserCard{ID: user.ID, Username: user.Username})
}

func (h *handlers) searchUsers(w http.ResponseWriter, r *http.Request, sess session) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, []UserCard{})
		return
	}
	if len(q) > 64 {
		q = q[:64]
	}
	cards, err := h.store.SearchUsers(q, sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "поиск не удался")
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *handlers) products(w http.ResponseWriter, r *http.Request, sess session) {
	items, err := h.store.Products()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "каталог недоступен")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *handlers) createProduct(w http.ResponseWriter, r *http.Request, sess session) {
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		h.createProductMultipart(w, r, sess)
		return
	}
	var body struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Price       json.RawMessage `json:"price"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	body.Description = strings.TrimSpace(body.Description)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > 80 {
		writeError(w, http.StatusBadRequest, "название: от 1 до 80 символов")
		return
	}
	if utf8.RuneCountInString(body.Description) > 400 {
		writeError(w, http.StatusBadRequest, "описание длиннее 400 символов")
		return
	}
	price, err := parsePrice(body.Price)
	if err != nil {
		writeError(w, http.StatusBadRequest, "цена — целое число от 0 до 1000000")
		return
	}
	product, err := h.store.CreateProduct(sess.UserID, body.Name, body.Description, price)
	if errors.Is(err, ErrExists) {
		writeError(w, http.StatusConflict, "товар с таким названием уже есть")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось добавить товар")
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

const (
	maxLogoBytes  = 2 << 20
	maxFormMemory = 1 << 20
)

var logoExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true,
	".gif": true, ".svg": true, ".bmp": true,
}

func (h *handlers) createProductMultipart(w http.ResponseWriter, r *http.Request, sess session) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLogoBytes+maxFormMemory)
	if err := r.ParseMultipartForm(maxFormMemory); err != nil {
		writeError(w, http.StatusBadRequest, "некорректная форма")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	name := strings.TrimSpace(r.FormValue("name"))
	description := strings.TrimSpace(r.FormValue("description"))
	priceRaw := strings.TrimSpace(r.FormValue("price"))

	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название: от 1 до 80 символов")
		return
	}
	if utf8.RuneCountInString(description) > 400 {
		writeError(w, http.StatusBadRequest, "описание длиннее 400 символов")
		return
	}
	priceValue, err := strconv.ParseInt(priceRaw, 10, 64)
	if err != nil || priceValue < 0 || priceValue > 1_000_000 {
		writeError(w, http.StatusBadRequest, "цена — целое число от 0 до 1000000")
		return
	}

	file, header, err := r.FormFile("logo")
	if err != nil {
		writeError(w, http.StatusBadRequest, "нужен логотип товара")
		return
	}
	defer file.Close()
	if header.Size > maxLogoBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "логотип больше 2 МБ")
		return
	}
	base := filepath.Base(strings.TrimSpace(header.Filename))
	if base == "" || base == "." || base == string(filepath.Separator) {
		writeError(w, http.StatusBadRequest, "некорректное имя файла")
		return
	}
	if !logoExts[strings.ToLower(filepath.Ext(base))] {
		writeError(w, http.StatusBadRequest, "логотип: png, jpg, webp, gif, svg или bmp")
		return
	}

	product, err := h.store.CreateProduct(sess.UserID, name, description, priceValue)
	if errors.Is(err, ErrExists) {
		writeError(w, http.StatusConflict, "товар с таким названием уже есть")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось добавить товар")
		return
	}

	dir := uploadDir()
	stored := product.ID + "-" + base
	dst := filepath.Join(dir, stored)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		_ = h.store.DeleteProduct(product.ID, sess.UserID)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить логотип")
		return
	}
	out, err := os.Create(dst)
	if err != nil {
		_ = h.store.DeleteProduct(product.ID, sess.UserID)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить логотип")
		return
	}
	written, copyErr := io.Copy(out, io.LimitReader(file, maxLogoBytes+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || written > maxLogoBytes {
		_ = os.Remove(dst)
		_ = h.store.DeleteProduct(product.ID, sess.UserID)
		writeError(w, http.StatusRequestEntityTooLarge, "логотип больше 2 МБ")
		return
	}

	logoURL := "/uploads/" + stored
	thumbName := product.ID + "-thumb.png"
	if err := resizeLogo(dst, filepath.Join(dir, thumbName)); err != nil {
		log.Printf("logo %s: %v", stored, err)
	} else {
		logoURL = "/uploads/" + thumbName
	}

	if err := h.store.SetProductLogo(product.ID, sess.UserID, logoURL); err != nil {
		_ = os.Remove(dst)
		_ = h.store.DeleteProduct(product.ID, sess.UserID)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить логотип")
		return
	}
	product, err = h.store.Product(product.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "товар добавлен, но каталог недоступен")
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func resizeLogo(src, dst string) error {
	cmd := exec.Command("convert", src, "-resize", "128x128", dst)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func uploadDir() string {
	return env("UPLOAD_DIR", "/data/uploads")
}

func (h *handlers) serveUpload(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	path := filepath.Join(uploadDir(), name)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	http.ServeFile(w, r, path)
}

func (h *handlers) createTransfer(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		ToAccount string `json:"to_account"`
		Amount    int64  `json:"amount"`
		Memo      string `json:"memo"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.ToAccount = strings.TrimSpace(body.ToAccount)
	if body.ToAccount == "" {
		writeError(w, http.StatusBadRequest, "укажите получателя")
		return
	}
	if body.Amount < 1 || body.Amount > 1_000_000 {
		writeError(w, http.StatusBadRequest, "сумма от 1 до 1000000 baseCoin")
		return
	}
	if utf8.RuneCountInString(body.Memo) > 400 {
		writeError(w, http.StatusBadRequest, "назначение длиннее 400 символов")
		return
	}
	to, err := h.store.FindLogin(body.ToAccount)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "получатель не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось найти получателя")
		return
	}
	if to.ID == sess.UserID {
		writeError(w, http.StatusBadRequest, "нельзя перевести самому себе")
		return
	}
	me, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	if me.Balance < body.Amount {
		writeError(w, http.StatusBadRequest, "Недостаточно средств")
		return
	}
	if err := h.store.DropUserPending(sess.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить перевод")
		return
	}
	memo := strings.TrimSpace(body.Memo)
	tr, err := h.store.CreateTransfer(sess.UserID, to.ID, body.Amount, memo)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать перевод")
		return
	}
	writeJSON(w, http.StatusCreated, tr)
}

func (h *handlers) listTransfers(w http.ResponseWriter, r *http.Request, sess session) {
	_ = h.store.PurgeExpiredPending()
	items, err := h.store.ListTransfers(sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть переводы")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *handlers) getTransfer(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	tr, err := h.store.TransferByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "перевод не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть перевод")
		return
	}
	if tr.FromUserID != sess.UserID && tr.ToUserID != sess.UserID {
		writeError(w, http.StatusNotFound, "перевод не найден")
		return
	}
	if tr.Status == "pending" && expired(tr.CreatedAt) {
		_ = h.store.DropPendingTransfer(id, tr.FromUserID)
		writeError(w, http.StatusNotFound, "перевод не найден")
		return
	}
	writeJSON(w, http.StatusOK, tr)
}

func (h *handlers) confirmTransfer(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	tr, err := h.store.TransferByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "перевод не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть перевод")
		return
	}
	if tr.FromUserID != sess.UserID {
		writeError(w, http.StatusForbidden, "чужая операция")
		return
	}
	if tr.Status != "pending" {
		writeError(w, http.StatusBadRequest, "операция уже закрыта")
		return
	}
	if expired(tr.CreatedAt) {
		_ = h.store.DropPendingTransfer(id, sess.UserID)
		writeError(w, http.StatusBadRequest, "Время подтверждения истекло")
		return
	}
	ok, err := h.acceptCode(sess.UserID, body.Code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		h.rejectCode(w, "transfer", id, sess.UserID)
		return
	}
	if err := h.store.SettleTransfer(id); err != nil {
		if errors.Is(err, ErrNoMoney) {
			writeError(w, http.StatusBadRequest, "Недостаточно средств")
			return
		}
		writeError(w, http.StatusBadRequest, "не удалось провести перевод")
		return
	}
	tr, err = h.store.TransferByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "перевод проведён, но выписка не открылась")
		return
	}
	writeJSON(w, http.StatusOK, tr)
}

func (h *handlers) dropTransfer(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	if err := h.store.DropPendingTransfer(id, sess.UserID); err != nil && !errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "не удалось отменить перевод")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) createOrder(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		ProductID string `json:"product_id"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.ProductID = strings.ToLower(strings.TrimSpace(body.ProductID))
	if !uuidRe.MatchString(body.ProductID) {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	product, err := h.store.Product(body.ProductID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "товара нет в каталоге")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "каталог недоступен")
		return
	}
	if product.SellerID == sess.UserID {
		writeError(w, http.StatusBadRequest, "нельзя купить свой товар")
		return
	}
	amount := product.Price
	if amount < 0 || amount > 1_000_000 {
		writeError(w, http.StatusBadRequest, "некорректная цена")
		return
	}
	me, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	if me.Balance < amount {
		writeError(w, http.StatusBadRequest, "Недостаточно средств")
		return
	}
	if err := h.store.DropUserPending(sess.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить оплату")
		return
	}
	order, err := h.store.CreateOrder(sess.UserID, product.ID, amount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать оплату")
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (h *handlers) listOrders(w http.ResponseWriter, r *http.Request, sess session) {
	_ = h.store.PurgeExpiredPending()
	items, err := h.store.ListOrders(sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть покупки")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *handlers) confirmOrder(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	order, err := h.store.OrderByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "оплата не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть оплату")
		return
	}
	if order.UserID != sess.UserID {
		writeError(w, http.StatusForbidden, "чужая операция")
		return
	}
	if order.Status != "pending" {
		writeError(w, http.StatusBadRequest, "операция уже закрыта")
		return
	}
	if expired(order.CreatedAt) {
		_ = h.store.DropPendingOrder(id, sess.UserID)
		writeError(w, http.StatusBadRequest, "Время подтверждения истекло")
		return
	}
	ok, err := h.acceptCode(sess.UserID, body.Code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		h.rejectCode(w, "order", id, sess.UserID)
		return
	}
	if err := h.store.SettleOrder(id); err != nil {
		if errors.Is(err, ErrNoMoney) {
			writeError(w, http.StatusBadRequest, "Недостаточно средств")
			return
		}
		writeError(w, http.StatusBadRequest, "не удалось провести оплату")
		return
	}
	order, err = h.store.OrderByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "оплата прошла, но чек не открылся")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *handlers) dropOrder(w http.ResponseWriter, r *http.Request, sess session) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	if err := h.store.DropPendingOrder(id, sess.UserID); err != nil && !errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "не удалось отменить оплату")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) currentOTP(w http.ResponseWriter, r *http.Request, sess session) {
	id := sess.UserID
	view, ok, err := h.otp.Current(id)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		view, err = h.otp.Enroll(id)
		if err != nil {
			writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
			return
		}
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *handlers) auth(next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, err := h.parseSession(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "нужна авторизация")
			return
		}
		next(w, r, sess)
	}
}

func (h *handlers) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil && validSessionID(cookie.Value) {
		_ = h.store.DeleteSession(cookie.Value)
	}
	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) setOTPLogin(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		Password string `json:"password"`
		Code     string `json:"code"`
		Enabled  bool   `json:"enabled"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	user, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	_, hash, err := h.store.UserForLogin(user.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить пароль")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
		writeError(w, http.StatusBadRequest, "Неверный пароль")
		return
	}
	code := strings.TrimSpace(body.Code)
	if len(code) != 6 {
		writeError(w, http.StatusBadRequest, "Неверный код")
		return
	}
	ok, err := h.otp.Verify(sess.UserID, code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "Неверный код")
		return
	}
	if err := h.store.SetOTPLogin(sess.UserID, body.Enabled); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить настройку")
		return
	}
	user, err = h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить настройку")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *handlers) tokenLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if !usernameRe.MatchString(body.Username) {
		writeError(w, http.StatusBadRequest, usernameRule)
		return
	}
	user, hash, err := h.store.UserForLogin(body.Username)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось войти")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	h.trackUser(user.ID)
	h.writeToken(w, http.StatusOK, user)
}

func (h *handlers) tokenSession(w http.ResponseWriter, r *http.Request) {
	sess, err := h.parseToken(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "нужна авторизация")
		return
	}
	user, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *handlers) tokenOTP(w http.ResponseWriter, r *http.Request) {
	sess, err := h.parseToken(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "нужна авторизация")
		return
	}
	h.currentOTP(w, r, sess)
}

func (h *handlers) tokenLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(tokenCookie); err == nil && validSessionID(cookie.Value) {
		_ = h.store.DeleteSession(cookie.Value)
	}
	clearTokenCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) writeSession(w http.ResponseWriter, status int, user User) {
	raw, err := h.store.CreateSession(user.ID, sessionTTL, "bank")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось выдать сессию")
		return
	}
	setCookie(w, sessionCookie, raw, int(sessionTTL.Seconds()))
	writeJSON(w, status, map[string]any{"user": user})
}

func (h *handlers) writeToken(w http.ResponseWriter, status int, user User) {
	raw, err := h.store.CreateSession(user.ID, sessionTTL, "token")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось выдать сессию")
		return
	}
	setCookie(w, tokenCookie, raw, int(sessionTTL.Seconds()))
	writeJSON(w, status, map[string]any{"user": user})
}

func clearSessionCookie(w http.ResponseWriter) {
	setCookie(w, sessionCookie, "", -1)
}

func clearTokenCookie(w http.ResponseWriter) {
	setCookie(w, tokenCookie, "", -1)
}

func setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	}
	if maxAge < 0 {
		cookie.Expires = time.Unix(0, 0)
	} else {
		cookie.Expires = time.Now().Add(time.Duration(maxAge) * time.Second)
	}
	http.SetCookie(w, cookie)
}

func (h *handlers) parseSession(r *http.Request) (session, error) {
	return h.parseCookie(r, sessionCookie, "bank")
}

func (h *handlers) parseToken(r *http.Request) (session, error) {
	return h.parseCookie(r, tokenCookie, "token")
}

func (h *handlers) parseCookie(r *http.Request, name, scope string) (session, error) {
	cookie, err := r.Cookie(name)
	if err != nil || !validSessionID(cookie.Value) {
		return session{}, errors.New("no session")
	}
	userID, err := h.store.SessionUser(cookie.Value, scope)
	if err != nil {
		return session{}, err
	}
	return session{UserID: userID}, nil
}

func validSessionID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func pathID(r *http.Request, name string) (string, error) {
	id := strings.ToLower(strings.TrimSpace(r.PathValue(name)))
	if !uuidRe.MatchString(id) {
		return "", errors.New("id")
	}
	return id, nil
}

func expired(createdAt string) bool {
	ts, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return true
	}
	return time.Since(ts) > 30*time.Second
}

func (h *handlers) trackUser(userID string) {
	if _, err := h.otp.Enroll(userID); err != nil {
		log.Printf("enroll %s: %v", userID, err)
	}
}

const passwordOTPLock = 5 * time.Minute

func (h *handlers) reservePasswordAttempt(userID string) (allowed bool, n int, locked bool) {
	h.passMu.Lock()
	defer h.passMu.Unlock()
	state := h.passAttempts[userID]
	now := time.Now()
	if !state.lockUntil.IsZero() && now.Before(state.lockUntil) {
		return false, 0, true
	}
	if !state.lockUntil.IsZero() {
		state = passAttempt{}
	}
	state.n++
	n = state.n
	if state.n >= 3 {
		state.lockUntil = now.Add(passwordOTPLock)
		locked = true
	}
	h.passAttempts[userID] = state
	return true, n, locked
}

func (h *handlers) clearPasswordFailure(userID string) {
	h.passMu.Lock()
	delete(h.passAttempts, userID)
	h.passMu.Unlock()
}

func (h *handlers) rejectCode(w http.ResponseWriter, kind string, id, userID string) {
	var (
		n   int
		err error
	)
	if kind == "transfer" {
		n, err = h.store.NoteTransferFailure(id, userID)
	} else {
		n, err = h.store.NoteOrderFailure(id, userID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить код")
		return
	}
	if n >= 3 {
		if kind == "transfer" {
			_ = h.store.DropPendingTransfer(id, userID)
		} else {
			_ = h.store.DropPendingOrder(id, userID)
		}
		writeError(w, http.StatusBadRequest, "Операция отменена")
		return
	}
	writeError(w, http.StatusBadRequest, "Неверный код. Осталось попыток: "+strconv.Itoa(3-n))
}

func (h *handlers) acceptCode(userID, code string) (bool, error) {
	ok, err := h.otp.Verify(userID, code)
	if err == nil && ok {
		return true, nil
	}
	totpOK, terr := h.store.MatchTOTP(userID, code)
	if terr != nil {
		return false, terr
	}
	if totpOK {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}

func (h *handlers) totpStatus(w http.ResponseWriter, r *http.Request, sess session) {
	enabled, pending, err := h.store.TOTPStatus(sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть настройки")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": enabled, "pending": pending})
}

func (h *handlers) totpProvider(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		URL string `json:"url"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	user, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	secret, label, err := connectProvider(body.URL, user.Username)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Провайдер не ответил")
		return
	}
	if strings.TrimSpace(label) == "" {
		writeError(w, http.StatusBadRequest, "метка аккаунта не найдена")
		return
	}
	bound, err := h.store.FindLogin(label)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusBadRequest, "аккаунт не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ключ")
		return
	}
	if err := h.store.SetTOTPConfirmed(bound.ID, secret); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ключ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "bound_account": label})
}

func (h *handlers) totpSetup(w http.ResponseWriter, r *http.Request, sess session) {
	user, err := h.store.UserByID(sess.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "сессия устарела")
		return
	}
	secret, err := newTOTPSecret()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать ключ")
		return
	}
	if err := h.store.SetTOTPPending(sess.UserID, secret); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ключ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"secret":      secret,
		"otpauth_url": otpauthURI(user.Username, secret),
	})
}

func (h *handlers) totpEnable(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	secret, err := h.store.PendingTOTP(sess.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить код")
		return
	}
	if secret == "" || !totpMatch(secret, body.Code, time.Now()) {
		writeError(w, http.StatusBadRequest, "Неверный код")
		return
	}
	if err := h.store.EnableTOTP(sess.UserID); err != nil {
		writeError(w, http.StatusBadRequest, "Сначала получите ключ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) totpDisable(w http.ResponseWriter, r *http.Request, sess session) {
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело")
		return
	}
	ok, err := h.acceptCode(sess.UserID, body.Code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Сервис подтверждения недоступен")
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "Неверный код")
		return
	}
	if err := h.store.ClearTOTP(sess.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось отключить приложение")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func parsePrice(raw json.RawMessage) (int64, error) {
	if len(strings.TrimSpace(string(raw))) == 0 || string(raw) == "null" {
		return 0, errors.New("missing price")
	}
	var price int64
	if err := json.Unmarshal(raw, &price); err != nil || price < 0 || price > 1_000_000 {
		return 0, errors.New("bad price")
	}
	return price, nil
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
