package ru.ctflab.controller;

import org.bouncycastle.asn1.x500.X500Name;
import org.bouncycastle.asn1.x500.style.BCStyle;
import org.bouncycastle.asn1.x500.style.IETFUtils;
import org.bouncycastle.pkcs.PKCS10CertificationRequest;
import org.bouncycastle.util.io.pem.PemObject;
import org.bouncycastle.util.io.pem.PemReader;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import ru.ctflab.model.UserIdentity;
import ru.ctflab.repository.UserIdentityRepository;
import ru.ctflab.service.CryptoService;
import org.bouncycastle.util.encoders.Base64;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.io.StringReader;
import java.security.*;
import java.security.cert.X509Certificate;
import java.util.List;
import java.util.Map;
import java.util.Optional;

@RestController
@RequestMapping("/certificates")
public class CertificateController {

	private final UserIdentityRepository identityRepository;
	private final CryptoService cryptoService;

	public CertificateController(UserIdentityRepository identityRepository, CryptoService cryptoService) {
		this.identityRepository = identityRepository;
		this.cryptoService = cryptoService;
	}

	@GetMapping("/check-uid")
	public ResponseEntity<Map<String, Boolean>> checkUid(@RequestParam("uid") String uid) {
		if (uid == null || uid.isBlank()) {
			return ResponseEntity.badRequest().build();
		}
		boolean exists = identityRepository.existsById(uid.trim());
		return ResponseEntity.ok(Map.of("exists", exists));
	}

	@PostMapping("/request")
	public ResponseEntity<?> requestCertificate(@RequestBody Map<String, String> request) {
		String password = request.get("password");
		String pemCsr = request.get("csr");

		if (password == null || pemCsr == null || password.isBlank() || pemCsr.isBlank()) {
			return ResponseEntity.badRequest().body("Поля password и csr обязательны.");
		}

		try {
			PemReader pemReader = new PemReader(new StringReader(pemCsr));
			PemObject pemObject = pemReader.readPemObject();
			if (pemObject == null) {
				return ResponseEntity.badRequest().body("Некорректный формат CSR.");
			}
			PKCS10CertificationRequest pkcs10Csr = new PKCS10CertificationRequest(pemObject.getContent());

			X500Name subject = pkcs10Csr.getSubject();
			if (subject.getRDNs(BCStyle.UID).length == 0) {
				return ResponseEntity.badRequest().body("Ошибка: Запрос CSR не содержит обязательного поля UID.");
			}
			String uidFromCsr = IETFUtils.valueToString(subject.getRDNs(BCStyle.UID)[0].getFirst().getValue());

			String passwordHash = String.valueOf(password.hashCode()); // В prod заменить на BCrypt
			Optional<UserIdentity> existingIdentity = identityRepository.findById(uidFromCsr);

			if (existingIdentity.isPresent()) {
				if (!existingIdentity.get().getPasswordHash().equals(passwordHash)) {
					return ResponseEntity.status(HttpStatus.FORBIDDEN).body("Этот UID уже занят. Неверный пароль!");
				}
			} else {
				identityRepository.save(new UserIdentity(uidFromCsr, passwordHash));
			}

			X509Certificate clientCert = cryptoService.issueClientCertificateFromCsr(pkcs10Csr);
			String pemCert = cryptoService.toPem(clientCert);
			return ResponseEntity.ok(Map.of(
					"certificate", pemCert,
					"status", existingIdentity.isPresent() ? "Успешно обновлено" : "Успешно выпущено"
			));

		} catch (Exception e) {
			return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).body("Ошибка УЦ: " + e.getMessage());
		}
	}

	@GetMapping(value = "/ca/intermediate.crt", produces = "application/pkix-cert")
	public ResponseEntity<byte[]> downloadIntermediateCa() {
		try {
			X509Certificate caCert = cryptoService.getCaCertificate();
			if (caCert == null) {
				return ResponseEntity.notFound().build();
			}

			return ResponseEntity.ok()
					.header(HttpHeaders.CONTENT_DISPOSITION, "attachment; filename=\"intermediate_ca.crt\"")
					.contentType(MediaType.parseMediaType("application/pkix-cert"))
					.body(caCert.getEncoded());
		} catch (Exception e) {
			return ResponseEntity.internalServerError().build();
		}
	}

}
