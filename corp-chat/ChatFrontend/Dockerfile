FROM registry.ctflab.local/ctffinal122026/node:20-alpine AS builder
WORKDIR /app

ARG SERVER_NAME=localhost
ENV VITE_SERVER_NAME=$SERVER_NAME

COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM registry.ctflab.local/ctffinal122026/nginx:alpine
ARG SERVER_NAME=localhost
ARG SERVER_IP=127.0.0.1
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.prod.conf /etc/nginx/conf.d/default.conf
RUN sed -i \
      -e "s/corp-chat\\.ctflab\\.local/${SERVER_NAME}/g" \
      -e "s/10\\.67\\.0\\.73/${SERVER_IP}/g" \
      /etc/nginx/conf.d/default.conf
EXPOSE 443
CMD ["nginx", "-g", "daemon off;"]
