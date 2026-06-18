# Web dashboard

Next.js 15 app for the OSINT Dominion API.

## Development

```bash
npm install
npm run dev
```

Set `NEXT_PUBLIC_API_URL` (default `http://localhost:8080`). The API must be running for live graph and collector data.

## Pages

| Route | Purpose |
|-------|---------|
| `/` | Main dashboard + graph + co-pilot |
| `/investigations` | Collector overview |
| `/entities` | Entity graph explorer |
| `/timeline` | Event timeline |
| `/evidence` | Evidence gallery |
| `/geoint` | Map layer (Kepler.gl planned) |
| `/settings` | Compliance / API key notes |

## Build

```bash
npm run build
npm start
```

Production image: `docker/frontend/Dockerfile`.
