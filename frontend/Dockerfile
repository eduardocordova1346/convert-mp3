# Dev: run Vite dev server (hot reload)
FROM node:20-alpine
WORKDIR /app

COPY package.json ./
RUN npm install

COPY . .
EXPOSE 5173
CMD ["npm", "run", "dev"]
