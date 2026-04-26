# Job Vacancy API

Sistema de gerenciamento de vagas de emprego com API RESTful em Go.

## Funcionalidades

- CRUD completo de vagas de emprego
- Gerenciamento de pessoas/candidatos
- Upload e parsing de currículos (PDF LinkedIn)
- Banco de dados PostgreSQL
- API documentada com Swagger

## Tecnologias

- Go 1.21+
- PostgreSQL 15+
- Docker & Docker Compose
- Gin Web Framework
- GORM
- Swagger

## Como executar

### Usando Docker Compose (Recomendado)

```bash
docker-compose up --build
```

### Manual

1. Configure o banco de dados:
```bash
cp .env.example .env
```

2. Execute as migrações:
```bash
make migrate
```

3. Inicie o servidor:
```bash
make run
```

## Endpoints da API

### Vagas
- `GET /api/v1/vacancies` - Listar vagas
- `GET /api/v1/vacancies/:id` - Buscar vaga por ID
- `POST /api/v1/vacancies` - Criar vaga
- `PUT /api/v1/vacancies/:id` - Atualizar vaga
- `DELETE /api/v1/vacancies/:id` - Deletar vaga
- `GET /api/v1/vacancies/search` - Buscar vagas por título/descrição

### Pessoas
- `GET /api/v1/people` - Listar pessoas
- `GET /api/v1/people/:id` - Buscar pessoa por ID
- `POST /api/v1/people` - Criar pessoa
- `PUT /api/v1/people/:id` - Atualizar pessoa
- `DELETE /api/v1/people/:id` - Deletar pessoa

### Currículos
- `GET /api/v1/resumes` - Listar currículos
- `GET /api/v1/resumes/:id` - Buscar currículo por ID
- `POST /api/v1/resumes` - Upload currículo (PDF)
- `POST /api/v1/resumes/parse-linkedin` - Parse PDF do LinkedIn
- `DELETE /api/v1/resumes/:id` - Deletar currículo

### Candidaturas
- `POST /api/v1/applications` - Criar candidatura
- `GET /api/v1/applications` - Listar candidaturas
- `GET /api/v1/applications/:id` - Buscar candidatura
- `PUT /api/v1/applications/:id/status` - Atualizar status

## Documentação API

Acesse `http://localhost:8080/swagger/` após iniciar o servidor.