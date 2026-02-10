# API REST com Go e React - Personalidades Históricas

Uma aplicação full-stack desenvolvida para listar e gerenciar personalidades históricas. O projeto utiliza um backend robusto em Go e um frontend moderno em React.

## 🚀 Tecnologias

### Backend
- **Linguagem:** Go (Golang)
- **Framework Web:** [Gorilla Mux](https://github.com/gorilla/mux)
- **ORM:** [GORM](https://gorm.io/)
- **Banco de Dados:** PostgreSQL
- **Middleware:** Gorilla Handlers (CORS)
- **Live Reload:** [Air](https://github.com/air-verse/air)

### Frontend
- **Biblioteca:** React
- **HTTP Client:** Axios
- **Estilização:** CSS3

## 📂 Estrutura do Projeto

```text
├── backend/          # Código fonte do servidor Go
├── frontend/         # Código fonte da aplicação React
├── go.work           # Workspace do Go
└── README.md         # Documentação do projeto
```

## 📋 Pré-requisitos

Antes de começar, você precisará ter instalado:
- [Go](https://golang.org/dl/) (versão 1.25.4 ou superior)
- [Node.js](https://nodejs.org/) (versão 16.x ou superior)
- [Docker](https://www.docker.com/) e Docker Compose

## 🛠️ Configuração e Instalação

### 1. Banco de Dados (Docker)
O projeto utiliza Docker para subir o PostgreSQL e o pgAdmin.
```bash
cd backend
docker-compose up -d
```

### 2. Backend (Go)
Navegue até a pasta do backend e instale as dependências:
```bash
cd backend
go mod tidy
```
Para executar o backend:
```bash
# Usando o Air para live reload
air

# Ou usando o comando padrão do Go
go run main.go
```
O servidor estará disponível em `http://localhost:8000`.

### 3. Frontend (React)
Navegue até a pasta do frontend e instale as dependências:
```bash
cd frontend
npm install
```
Para executar o frontend:
```bash
npm start
```
A aplicação estará disponível em `http://localhost:3000`.

> **Nota:** Se você estiver usando Node.js 17+, o script já está configurado para usar o `--openssl-legacy-provider` para evitar problemas de compatibilidade com o `react-scripts`.

## 🛣️ API Endpoints

| Método | Endpoint | Descrição |
| :--- | :--- | :--- |
| `GET` | `/` | Home Page |
| `GET` | `/api/personalidades` | Lista todas as personalidades |
| `GET` | `/api/personalidades/{id}` | Busca personality por ID |
| `POST` | `/api/personalidades` | Cria uma nova personalidade |
| `PUT` | `/api/personalidades/{id}` | Edita uma personalidade existente |
| `DELETE` | `/api/personalidades/{id}` | Remove uma personalidade |

## ⚙️ Configurações Adicionais

### CORS
O backend está configurado para aceitar requisições de `http://localhost:3000`. Se mudar a porta do frontend, ajuste no arquivo `backend/config/routes/routes.go`.

### Go Workspaces
Este projeto utiliza `go.work` para gerenciar o módulo dentro da subpasta. Isso garante que as ferramentas de linting e autocomplete do VS Code funcionem corretamente.
