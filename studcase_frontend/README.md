StudCase — frontend 'killer features' demo

Что внутри:
- React + Vite проект (русский интерфейс, мессенджерный стиль).
- Реализованы UI/UX для 20 фич (frontend-side): чат по заявке, шаблоны, быстрые заявки, файлообмен UI, SSE, PDF link, admin bulk, export button, push stub, PWA manifest & service worker, onboarding hints, MFA UI stub, SSO button placeholders, analytics placeholders.
- Проект ожидает backend на http://localhost:3000 (vite proxy настроен).

Запуск:
1. Распаковать архив
2. cd в папку проекта
3. npm install
4. npm run dev
5. Открой http://localhost:5173

Примечания:
- Некоторые фичи требуют бэкенд-реализации (messages, files, templates, pdf, admin endpoints). UI реализован и будет работать с настоящими эндпоинтами при наличии back-end.
- SSE подключается к /api/stream?user_id=...&access_token=... (EventSource не поддерживает headers).
- Service worker и push — демо-реализация; для реальной работы нужна интеграция web-push на бэке.
