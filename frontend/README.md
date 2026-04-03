# Frontend

Vue 3 frontend for the payment dashboard take-home project.

## Stack

- Vue 3
- TypeScript
- Vite
- Tailwind CSS
- Pinia
- Vue Router
- Axios

## Run Locally

From the repository root:

```bash
cd frontend
npm install
npm run dev
```

Frontend default address:

```bash
http://127.0.0.1:5173
```

Login page:

```bash
http://127.0.0.1:5173/login
```

Dashboard page:

```bash
http://127.0.0.1:5173/dashboard
```

## Environment

Example `.env`:

```bash
VITE_API_BASE_URL=http://127.0.0.1:8080
```

Make sure the backend is running before opening the frontend.

## Features

- login page at `/login`
- protected dashboard route at `/dashboard`
- JWT stored in Pinia + `localStorage`
- role-aware payment actions
- payment summary widgets
- payment filtering by status
- loading and error states for API requests

## Build

```bash
npm run build
```

Preview production build:

```bash
npm run preview
```

## Troubleshooting

If login fails:

- confirm backend is running on `http://127.0.0.1:8080`
- confirm `VITE_API_BASE_URL` points to the correct backend URL
- restart `npm run dev` after changing frontend `.env`

If the dashboard is empty:

- confirm login succeeded
- confirm backend `/dashboard/v1/payments` returns data
- restart backend if you recently changed seed logic
