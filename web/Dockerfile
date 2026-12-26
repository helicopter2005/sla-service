FROM node:24-alpine AS ui
WORKDIR /ui
COPY package*.json ./
RUN SCARF_ANALYTICS=false npm ci
COPY . .
RUN npm run build
FROM nginx:alpine
COPY --from=api_contract /sla.json /usr/share/nginx/html/swagger/openapi.json
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=ui /ui/dist /usr/share/nginx/html
