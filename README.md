# Museum Loan API 🏛️

Uma API RESTful desenvolvida em **Go (Golang)** projetada para gerenciar e controlar a circulação, exibição, restauração e empréstimos de itens de acervos de museus (artefatos).

---

## Finalidade do Projeto

A finalidade desta API é fornecer um sistema robusto e estruturado para que instituições culturais e museus possam:
1. **Controlar o Acervo de Artefatos:** Cadastrar e monitorar o estado físico e de disponibilidade de peças históricas e artísticas.
2. **Gerenciar Usuários:** Manter registros de pesquisadores, curadores, historiadores ou parceiros autorizados a interagir com o acervo.
3. **Registrar Empréstimos (Loans):** Controlar quais artefatos estão emprestados, para quem, a data de empréstimo, a data de devolução prevista/efetiva e o status atual da transação.

---

## Tecnologias e Dependências

- **Linguagem:** Go (v1.26.1)
- **Roteamento HTTP:** [go-chi/chi/v5](https://github.com/go-chi/chi)
- **Validação de Entrada:** [go-playground/validator/v10](https://github.com/go-playground/validator)

---

## Estrutura de Diretórios

O projeto segue um padrão arquitetural limpo e modularizado:

```
├── cmd/
│   └── api/
│       └── main.go         # Ponto de entrada da aplicação e inicialização do servidor
├── internal/
│   ├── artifact/           # Regras de negócio, modelos e rotas relacionados aos artefatos
│   ├── loan/               # Regras de negócio, modelos e rotas relacionados a empréstimos
│   └── user/               # Regras de negócio, modelos e rotas relacionados a usuários
├── pkg/
│   └── httputil/           # Utilitários compartilhados para respostas HTTP padronizadas
├── go.mod                  # Definição de dependências do módulo Go
└── README.md               # Documentação do projeto
```

---

## Principais Entidades e Fluxos

### 1. Usuários (`User`)
Representa a pessoa ou entidade envolvida na solicitação.
- **Campos principais:** `id`, `name`, `email`, `createdAt`, `updatedAt`, `isDeleted`.
- **Endpoints (`/users`):**
  - `POST /users` - Cria um novo usuário
  - `GET /users` - Lista todos os usuários
  - `GET /users/{id}` - Busca um usuário por ID
  - `PATCH /users/{id}` - Atualiza dados do usuário
  - `DELETE /users/{id}` - Remove logicamente o usuário

### 2. Artefatos (`Artifact`)
Representa a peça de acervo gerenciada pelo museu.
- **Categorias suportadas:**
  - `ESCULTURA`
  - `PINTURA`
  - `FOSSIL`
  - `TEXTIL`
- **Status da peça:**
  - `DISPONIVEL`
  - `EMPRESTADO`
  - `EM_EXIBICAO`
  - `RESTAURACAO`
- **Endpoints (`/Artifacts`):**
  - `POST /Artifacts` - Cria um novo artefato
  - `GET /Artifacts` - Lista todos os artefatos
  - `GET /Artifacts/{id}` - Busca um artefato específico
  - `PATCH /Artifacts/{id}` - Atualiza um artefato
  - `DELETE /Artifacts/{id}` - Remove logicamente o artefato

### 3. Empréstimos (`Loan`)
Gerencia o fluxo de empréstimo e devolução de um artefato para um usuário.
- **Status do empréstimo:**
  - `PENDENTE`
  - `FINALIZADO`
- **Endpoints (`/loans`):**
  - `POST /loans` - Registra a saída (empréstimo) de um artefato para um usuário
  - `GET /loans` - Lista todos os empréstimos registrados
  - `GET /loans/{id}` - Consulta um empréstimo por ID
  - `GET /loans/user/{id}` - Consulta todos os empréstimos ativos de um determinado usuário
  - `PATCH /loans/{id}` - Registra a devolução do artefato (atualizando status para finalizado)

---

## Como Rodar o Projeto Localmente

1. Certifique-se de ter o **Go** instalado na máquina (versão >= 1.26).
2. Clone o repositório e navegue até a pasta raiz.
3. Instale as dependências:
   ```bash
   go mod download
   ```
4. Execute o servidor de desenvolvimento:
   ```bash
   go run cmd/api/main.go
   ```
5. O servidor estará ativo em `http://localhost:8080`.
