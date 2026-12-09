FROM registry.ctflab.local/ctffinal122026/gradle:8.7-jdk21 AS builder
WORKDIR /build

COPY build.gradle settings.gradle ./
COPY CA/ CA/

RUN mkdir -p ChatBackend
RUN gradle :CA:fatJar --no-daemon


FROM registry.ctflab.local/ctffinal122026/eclipse-temurin:21-jre-jammy
WORKDIR /app

COPY --from=builder /build/CA/build/libs/ca-server.jar /app/ca-server.jar

COPY CA/src/main/resources/ca.properties /app/ca.properties
COPY CA/src/main/resources/hibernate.properties /app/hibernate.properties
COPY CA/src/main/resources/hibernate.cfg.xml /app/hibernate.cfg.xml

EXPOSE 8000
ENTRYPOINT ["java", "-jar", "/app/ca-server.jar"]
