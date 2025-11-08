# Liveness Detection Frontend

React TypeScript frontend for liveness detection application.

## Setup

1. **Install dependencies**
   ```bash
   npm install
   # or
   pnpm install
   ```

2. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your API URLs
   ```

3. **Start development server**
   ```bash
   npm run dev
   # or
   pnpm dev
   ```

## Building

```bash
# Build for production
npm run build

# Preview production build
npm run preview
```

## Project Structure

```
src/
├── components/     # Reusable UI components
├── hooks/          # Custom React hooks
├── pages/          # Page components
├── services/       # API service functions
├── stores/         # Zustand state stores
└── utils/          # Utility functions
```

## Technologies

- React 18
- TypeScript
- Vite
- Tailwind CSS
- Zustand
- React Query
- Axios

## Docker

```bash
# Build image
docker build -t liveness-frontend .

# Run container
docker run -p 3000:80 liveness-frontend
```

