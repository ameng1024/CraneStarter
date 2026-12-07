# 生产镜像：只装预构建的 Admin 静态产物，不在服务器上跑 Node / Umi 构建
FROM nginx:1.29-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY dist/ /usr/share/nginx/html/

EXPOSE 80
