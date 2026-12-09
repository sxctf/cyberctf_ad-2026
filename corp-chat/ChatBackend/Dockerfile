FROM registry.ctflab.local/ctffinal122026/gradle:8.12-jdk21 AS builder
WORKDIR /app

COPY ChatBackend/build.gradle ./

RUN gradle dependencies --no-daemon

COPY ChatBackend/src ./src
RUN gradle war --no-daemon

FROM registry.ctflab.local/ctffinal122026/tomcat:11.0-jdk21

RUN rm -rf /usr/local/tomcat/webapps/*

COPY ChatBackend/server.xml /usr/local/tomcat/conf/server.xml
COPY --from=builder /app/build/libs/ChatBackend.war /usr/local/tomcat/webapps/ROOT.war

EXPOSE 8443
CMD ["catalina.sh", "run"]
