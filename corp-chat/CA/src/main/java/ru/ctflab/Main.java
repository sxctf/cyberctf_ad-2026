package ru.ctflab;

import org.apache.catalina.Context;
import org.apache.catalina.connector.Connector;
import org.apache.catalina.startup.Tomcat;
import org.apache.catalina.valves.AccessLogValve;
import org.apache.coyote.http11.Http11NioProtocol;
import org.apache.tomcat.util.descriptor.web.FilterDef;
import org.apache.tomcat.util.descriptor.web.FilterMap;
import org.apache.tomcat.util.net.SSLHostConfig;
import org.apache.tomcat.util.net.SSLHostConfigCertificate;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.bridge.SLF4JBridgeHandler;
import org.springframework.web.context.support.AnnotationConfigWebApplicationContext;
import org.springframework.web.servlet.DispatcherServlet;

import java.io.File;
import java.io.FileNotFoundException;
import java.net.URL;

public class Main {

	private static final Logger log = LoggerFactory.getLogger(Main.class);

	public static void main(String[] args) {
		// Перенаправляем стандартные логи Embedded Tomcat (JUL) в SLF4J/Logback
		SLF4JBridgeHandler.removeHandlersForRootLogger();
		SLF4JBridgeHandler.install();

		try {
			Tomcat tomcat = new Tomcat();
			String baseDir = getEnvOrDefault("TOMCAT_BASE_DIR", "/tmp/tomcat-ca");
			tomcat.setBaseDir(baseDir);

			URL staticResource = Main.class.getClassLoader().getResource("static");
			if (staticResource == null) {
				throw new FileNotFoundException("Папка static не найдена в resources! Убедитесь, что проект скомпилирован.");
			}
			String docBase = new File(".").getAbsolutePath();
			Context context = tomcat.addContext("", docBase);

			// Включаем Access Log для фиксации запросов к CA (IP, статус, метод, путь)
			configureAccessLog(context);

			AnnotationConfigWebApplicationContext springContext = new AnnotationConfigWebApplicationContext();
			springContext.register(AppConfig.class, SecurityConfig.class);

			int caPort = getEnvAsInt("CA_PORT", 8080);
			String keystorePath = getEnvOrDefault("CA_SSL_KEYSTORE", "/app/certs/keystore.p12");
			String keystorePassword = getEnvOrDefault("CA_SSL_PASSWORD", "changeit");
			String keystoreType = "PKCS12";

			log.info("Initializing CA server on port {}, keystore: {}", caPort, keystorePath);

			Connector httpsConnector = createSslConnector(caPort, keystorePath, keystorePassword, keystoreType);
			tomcat.getService().addConnector(httpsConnector);
			tomcat.setConnector(httpsConnector);

			DispatcherServlet dispatcherServlet = new DispatcherServlet(springContext);
			Tomcat.addServlet(context, "dispatcherServlet", dispatcherServlet);
			context.addServletMappingDecoded("/", "dispatcherServlet");

			FilterDef filterDef = new FilterDef();
			filterDef.setFilterName("springSecurityFilterChain");
			filterDef.setFilterClass("org.springframework.web.filter.DelegatingFilterProxy");
			context.addFilterDef(filterDef);

			FilterMap filterMap = new FilterMap();
			filterMap.setFilterName("springSecurityFilterChain");
			filterMap.addURLPatternDecoded("/*");
			context.addFilterMap(filterMap);

			tomcat.start();
			log.info("CA server started successfully on port {}", caPort);
			tomcat.getServer().await();
		} catch (Exception e) {
			log.error("Fatal error during CA server startup", e);
			System.exit(1);
		}
	}

	private static void configureAccessLog(Context context) {
		String logDir = getEnvOrDefault("LOG_DIR", "/app/logs");
		new File(logDir).mkdirs();

		AccessLogValve accessLogValve = new AccessLogValve();
		accessLogValve.setDirectory(logDir);
		accessLogValve.setPrefix("ca-access");
		accessLogValve.setSuffix(".log");
		accessLogValve.setPattern("%h %l %u %t \"%r\" %s %b %Dms");
		context.getPipeline().addValve(accessLogValve);
	}

	private static String getEnvOrDefault(String name, String defaultValue) {
		String value = System.getenv(name);
		return (value != null && !value.isBlank()) ? value.trim() : defaultValue;
	}

	private static int getEnvAsInt(String name, int defaultValue) {
		String value = System.getenv(name);
		if (value == null || value.isBlank()) {
			return defaultValue;
		}
		try {
			return Integer.parseInt(value.trim());
		} catch (NumberFormatException e) {
			throw new IllegalArgumentException("Некорректное числовое значение переменной окружения " + name + ": " + value, e);
		}
	}

	private static Connector createSslConnector(int port, String keystorePath, String keystorePassword, String keystoreType) {
		Connector connector = new Connector(Http11NioProtocol.class.getName());
		connector.setPort(port);
		connector.setSecure(true);
		connector.setScheme("https");

		Http11NioProtocol protocol = (Http11NioProtocol) connector.getProtocolHandler();
		protocol.setSSLEnabled(true);

		SSLHostConfig sslHostConfig = new SSLHostConfig();
		SSLHostConfigCertificate certificate = new SSLHostConfigCertificate(sslHostConfig, SSLHostConfigCertificate.Type.RSA);
		certificate.setCertificateKeystoreFile(keystorePath);
		certificate.setCertificateKeystorePassword(keystorePassword);
		certificate.setCertificateKeystoreType(keystoreType);

		sslHostConfig.addCertificate(certificate);
		protocol.addSslHostConfig(sslHostConfig);

		return connector;
	}
}
