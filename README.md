
# MarketLens — Financial Market Dashboard

A full-stack financial market dashboard built with Go Fiber and Vue 3, featuring interactive historical price charts and real market data from external APIs.

## Live Demo

**Website:** https://marketlens-web-zlot.onrender.com

## Features

- Interactive financial market dashboard
- USD/THB exchange rate monitoring
- WTI crude oil historical prices
- Brent crude oil historical prices
- Gold (XAU/USD) historical prices
- Custom date range selection
- Interactive charts powered by Apache ECharts
- REST API integration with external market data providers
- Responsive dark-themed dashboard

## Tech Stack

### Backend
- Go
- Fiber v2
- REST API
- HTTP Client
- Environment Variables
- CORS Middleware

### Frontend
- Vue 3
- Vite
- JavaScript
- Apache ECharts
- HTML & CSS

### Deployment
- GitHub — Source Code
- Render Web Service — Backend
- Render Static Site — Frontend

## Data Sources

| Asset | Provider |
|-------|----------|
| USD/THB | Frankfurter API |
| WTI Oil | U.S. Energy Information Administration (EIA) |
| Brent Oil | U.S. Energy Information Administration (EIA) |
| Gold | XAUS |

## System Architecture

User Browser
    |
    v
Vue 3 Frontend (Render)
    |
    v
Go Fiber REST API (Render)
    |
    v
External Market Data APIs
    |
    v
JSON Response -> Vue -> ECharts

## Project Structure

financial-market-dashboard/
├── backend/
│   ├── main.go
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   ├── package.json
│   └── vite.config.js
├── .gitignore
└── README.md

## Security

- API keys are stored in environment variables.
- Sensitive `.env` files are excluded from Git.
- Backend CORS is configured for the deployed frontend.

## Project Status

Deployed on Render with working market data APIs and interactive financial charts.

## Author

Anapat Chansong

GitHub: https://github.com/ANPTCSNG
