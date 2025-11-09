FROM node:24-alpine

WORKDIR /app

# Install dependencies
COPY package.json pnpm-lock.yaml ./

RUN npm install -g pnpm && pnpm install

# Copy the rest of the application
COPY . .

# Build the frontend application
RUN pnpm build

# Expose the port the app runs on
EXPOSE 3000

# Start the application
CMD ["pnpm", "start"]