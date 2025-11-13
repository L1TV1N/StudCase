# 🎓 StudCase — цифровой помощник студента  
Полноценная система для подачи, обработки и сопровождения студенческих заявок.  
Разработано для MAX-хакатона, в стиле мессенджера MAX.

---

# 🚀 Возможности проекта

## 🔥 Killer Features (20+)
- Единый личный кабинет студента  
- Подача заявок в 1 клик  
- Автоматическое определение типа заявки (AI-классификация)  
- Онбординг студента  
- Профиль с валидацией, фото, статусами и прогрессом заполнения  
- История заявок с живыми обновлениями  
- Комментарии и переписка по каждой заявке  
- Прикрепление файлов  
- Генерация PDF (справка/академ/общежитие)  
- Уведомления в реальном времени (SSE)  
- Автоматическая проверка статуса заявки  
- Система ролей: Student / Admin / SuperAdmin  
- Админ-панель с фильтрами  
- Массовое подтверждение / отклонение заявок  
- Экспорт CSV  
- Webhook интеграция с мессенджером MAX  
- Полный Audit Log (кто что делал и когда)  
- Готовый Docker Compose для продакшена  
- Адаптивный удобный UI в стиле MAX Messenger  
- Темная/светлая тема  
- Улучшенные уведомления и обработка ошибок  

---

# 🏗 Архитектура проекта



StudCase/
│
├── backend/
│ └── studcase_backend_pkg/
│ ├── cmd/studcase # Точка входа
│ ├── internal/
│ │ ├── db # Работа с базой
│ │ ├── models # GORM модели
│ │ ├── handlers # Контроллеры и логика
│ │ ├── seed # Инициализация БД
│ │ ├── middleware # Auth, RBAC
│ │ └── broker # SSE уведомления
│ ├── go.mod
│ └── Dockerfile
│
├── frontend/
│ ├── src/ # Vite + React код
│ ├── public/
│ ├── dist/ # продакшен билд
│ ├── package.json
│ ├── Dockerfile
│ └── nginx.conf
│
├── docker-compose.yml
├── .gitignore
└── README.md


---

# ⚙️ Установка и запуск

## 🧪 Локальная разработка

### Backend
```bash
cd backend/studcase_backend_pkg
go mod tidy
go run ./cmd/studcase

Frontend
cd studcase_frontend
npm install
npm run dev

🐳 Продакшен через Docker Compose

В корне проекта:

docker compose build
docker compose up -d


После запуска:

Backend → http://localhost:3000

Frontend (через nginx) → http://localhost

🔑 Доступы по умолчанию
Роль	Логин	Пароль
Admin	admin@local	admin123
📡 API

Backend включает:

/api/auth/login, /register

/api/profile (GET/PUT)

/api/requests (CRUD)

/api/admin/… (approve / reject / export)

/api/templates

/webhook (интеграция с MAX)

/api/stream (SSE)

🛡 Безопасность

JWT авторизация

Хэширование паролей (bcrypt)

RBAC (Student/Admin/SuperAdmin)

CORS

Rate-limit (возможность расширения)

Webhook HMAC

🧩 Технологии
Backend

Go 1.20+

Gorilla Mux

GORM

SQLite (glebarez/modernc)

JWT

SSE

Frontend

Vite + React

Zustand / Context state

полностью русская локализация

MAX Messenger UI

DevOps

Docker

Docker Compose

Nginx
