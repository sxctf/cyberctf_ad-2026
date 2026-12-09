package ru.ctflab.service;

import org.bouncycastle.asn1.x500.X500Name;
import org.bouncycastle.asn1.x509.AccessDescription;
import org.bouncycastle.asn1.x509.AuthorityInformationAccess;
import org.bouncycastle.asn1.x509.Extension;
import org.bouncycastle.asn1.x509.GeneralName;
import org.bouncycastle.cert.X509CertificateHolder;
import org.bouncycastle.cert.X509v3CertificateBuilder;
import org.bouncycastle.cert.jcajce.JcaX509CertificateConverter;
import org.bouncycastle.cert.jcajce.JcaX509CertificateHolder;
import org.bouncycastle.cert.jcajce.JcaX509v3CertificateBuilder;
import org.bouncycastle.jce.provider.BouncyCastleProvider;
import org.bouncycastle.openssl.jcajce.JcaPEMWriter;
import org.bouncycastle.operator.ContentSigner;
import org.bouncycastle.operator.jcajce.JcaContentSignerBuilder;
import org.bouncycastle.pkcs.PKCS10CertificationRequest;
import org.bouncycastle.pkcs.jcajce.JcaPKCS10CertificationRequest;
import org.bouncycastle.pkcs.jcajce.JcaPKCS10CertificationRequestBuilder;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import jakarta.annotation.PostConstruct;
import java.io.*;
import java.math.BigInteger;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.security.*;
import java.security.cert.CertificateException;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.security.spec.PKCS8EncodedKeySpec;
import java.security.spec.X509EncodedKeySpec;
import java.util.Date;

@Service
public class CryptoService {

	private static final Logger log = LoggerFactory.getLogger(CryptoService.class);

	@Value("${ca.data.dir:/app/ca-data}")
	private String dataDir;
	@Value("${ca.filename.private-key:ca_private.key}")
	private String privateKeyName;
	@Value("${ca.filename.public-key:ca_public.key}")
	private String publicKeyName;
	@Value("${ca.filename.csr:ca_request.csr}")
	private String csrName;
	@Value("${ca.filename.cert:signed_ca.crt}")
	private String certName;
	@Value("${corporatechat.ca.port:8000}")
	private String caPort;
	@Value("${SERVER_NAME:localhost}")
	private String caHost;
	@Value("${ca.certificate.common.name:teamN}")
	private String teamName;

	private PrivateKey caPrivateKey;
	private PublicKey caPublicKey;
	private X509Certificate caCertificate;

	public CryptoService() {
		Security.addProvider(new BouncyCastleProvider());
	}

	@PostConstruct
	public void init() throws Exception {
		Files.createDirectories(Paths.get(dataDir));
		loadOrCreateCaKeys();
	}

	private void loadOrCreateCaKeys() throws Exception {
		Path privPath = Paths.get(dataDir, privateKeyName);
		Path pubPath = Paths.get(dataDir, publicKeyName);
		Path certPath = Paths.get(dataDir, certName);

		if (Files.exists(privPath) && Files.exists(pubPath)) {
			log.info("[CA] Ключи УЦ найдены в {}. Загрузка из PEM-файлов...", dataDir);
			byte[] privBytes = Files.readAllBytes(privPath);
			String privStr = new String(privBytes).replaceAll("-----[A-Z ]+-----", "").replaceAll("\\s", "");
			PKCS8EncodedKeySpec privSpec = new PKCS8EncodedKeySpec(java.util.Base64.getDecoder().decode(privStr));
			KeyFactory kf = KeyFactory.getInstance("RSA", "BC");
			this.caPrivateKey = kf.generatePrivate(privSpec);

			byte[] pubBytes = Files.readAllBytes(pubPath);
			String pubStr = new String(pubBytes).replaceAll("-----[A-Z ]+-----", "").replaceAll("\\s", "");
			X509EncodedKeySpec pubSpec = new X509EncodedKeySpec(java.util.Base64.getDecoder().decode(pubStr));
			this.caPublicKey = kf.generatePublic(pubSpec);
		} else {
			log.info("[CA] Приватный ключ отсутствует. Генерация новой RSA-2048 пары и CSR для CN='{}'...", teamName);
			KeyPairGenerator keyGen = KeyPairGenerator.getInstance("RSA", "BC");
			keyGen.initialize(2048);
			KeyPair pair = keyGen.generateKeyPair();
			this.caPrivateKey = pair.getPrivate();
			this.caPublicKey = pair.getPublic();

			savePemObject("PRIVATE KEY", caPrivateKey.getEncoded(), privPath);
			savePemObject("PUBLIC KEY", caPublicKey.getEncoded(), pubPath);

			String csrPem = generateCaCsr();
			Path csrPath = Paths.get(dataDir, csrName);
			Files.write(csrPath, csrPem.getBytes());
			log.info("[CA] Файл запроса CSR сохранён на диск: {}", csrPath);
		}

		if (Files.exists(certPath)) {
			try (InputStream fis = Files.newInputStream(certPath)) {
				CertificateFactory cf = CertificateFactory.getInstance("X.509", "BC");
				this.caCertificate = (X509Certificate) cf.generateCertificate(fis);
				log.info("[CA] Сертификат УЦ загружен (Subject: '{}', Serial: {}, ValidUntil: {}). УЦ в рабочем режиме.",
						caCertificate.getSubjectX500Principal().getName(),
						caCertificate.getSerialNumber().toString(16),
						caCertificate.getNotAfter());
			}
		} else {
			log.warn("[CA] Сертификат УЦ '{}' отсутствует в {}! Выпуск пользовательских сертификатов заблокирован.",
					certName, dataDir);
		}
	}

	public String generateCaCsr() throws Exception {
		X500Name subject = new X500Name("CN=" + teamName + ", O=CTF Final 2026, C=RU");
		JcaPKCS10CertificationRequestBuilder builder = new JcaPKCS10CertificationRequestBuilder(subject, caPublicKey);
		ContentSigner signer = new JcaContentSignerBuilder("SHA256withRSA").setProvider("BC").build(caPrivateKey);
		PKCS10CertificationRequest csr = builder.build(signer);

		StringWriter stringWriter = new StringWriter();
		try (JcaPEMWriter pemWriter = new JcaPEMWriter(stringWriter)) {
			pemWriter.writeObject(csr);
		}
		return stringWriter.toString();
	}

	public X509Certificate issueClientCertificateFromCsr(PKCS10CertificationRequest csr) throws Exception {
		X500Name subject = csr.getSubject();

		if (caCertificate == null) {
			log.error("[AUDIT] Отказ в выпуске сертификата для Subject='{}': сертификат УЦ не загружен", subject);
			throw new IllegalStateException("Выпуск сертификатов невозможен: Сертификат издающего УЦ отсутствует в каталоге ca-data!");
		}

		JcaPKCS10CertificationRequest jcaCsr = new JcaPKCS10CertificationRequest(csr).setProvider("BC");
		PublicKey clientPublicKey = jcaCsr.getPublicKey();
		X500Name issuer = new JcaX509CertificateHolder(caCertificate).getSubject();
		BigInteger serial = BigInteger.valueOf(System.currentTimeMillis());
		Date notBefore = new Date();
		Date notAfter = new Date(System.currentTimeMillis() + 365L * 24 * 60 * 60 * 1000);

		X509v3CertificateBuilder certBuilder = new JcaX509v3CertificateBuilder(
				issuer, serial, notBefore, notAfter, subject, clientPublicKey);

		ContentSigner signer = new JcaContentSignerBuilder("SHA256withRSA").setProvider("BC").build(caPrivateKey);
		AccessDescription caIssuers = new AccessDescription(
				AccessDescription.id_ad_caIssuers,
				new GeneralName(
						GeneralName.uniformResourceIdentifier,
						String.format("https://%s:%s/certificates/ca/intermediate.crt", caHost, caPort)
				)
		);

		certBuilder.addExtension(
				Extension.authorityInfoAccess,
				false,
				new AuthorityInformationAccess(caIssuers)
		);

		X509CertificateHolder holder = certBuilder.build(signer);
		X509Certificate issuedCert = new JcaX509CertificateConverter().setProvider("BC").getCertificate(holder);

		log.info("[AUDIT] Выпущен клиентский сертификат: Subject='{}', SerialHex={}, KeyAlg={}, ValidUntil='{}'",
				subject,
				serial.toString(16),
				clientPublicKey.getAlgorithm(),
				notAfter);

		return issuedCert;
	}

	private void savePemObject(String type, byte[] encoded, Path path) throws IOException {
		StringWriter sw = new StringWriter();
		try (JcaPEMWriter pw = new JcaPEMWriter(sw)) {
			pw.writeObject(new org.bouncycastle.util.io.pem.PemObject(type, encoded));
		}
		Files.write(path, sw.toString().getBytes());
	}

	public String toPem(X509Certificate certificate) throws IOException {
		StringWriter stringWriter = new StringWriter();
		try (JcaPEMWriter pemWriter = new JcaPEMWriter(stringWriter)) {
			pemWriter.writeObject(certificate);
		}
		return stringWriter.toString();
	}

	public X509Certificate getCaCertificate() {
		return caCertificate;
	}

}
