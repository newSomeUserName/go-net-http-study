# Go net/http Study

My main goal is to learn how to write backends in Go.

In this repository I study the standard `net/http` package in depth, from a first server to the small details. After that I move on to Gin. Each folder is a small standalone program about one topic.

## Plan

### Basics

- [x] **01. Hello server**: `HandleFunc`, `ListenAndServe`
- [ ] **02. Handlers**: `Handler` interface, `HandlerFunc`, `Handle` vs `HandleFunc`, `DefaultServeMux` vs `NewServeMux`
- [ ] **03. Routing**: methods, `{id}`, `{path...}`, `{$}`, pattern precedence, host patterns, trailing slash, `404` and `405`, `StripPrefix`
- [ ] **04. Request**: method, URL, query parameters, headers, `Host`, `RemoteAddr`, body
- [ ] **05. Response**: `Header`, `WriteHeader`, `Write` and their order, status codes, `Content-Type` detection, `Error`, `Redirect`

### Working with data

- [x] **06. JSON**: decoding, encoding, validation, unknown fields, `MaxBytesReader`
- [ ] **07. Forms and uploads**: `ParseForm`, `FormValue`, `PostForm`, `FormFile`, `MultipartReader`
- [ ] **08. Cookies**: `SetCookie`, `HttpOnly`, `Secure`, `SameSite`, expiration
- [ ] **09. Static files**: `FileServer`, `FileServerFS`, `ServeFile`, `ServeContent`, `embed`, caching, range requests

### Server

- [ ] **10. Middleware**: chaining, logging, panic recovery, wrapping `ResponseWriter`, basic auth
- [ ] **11. Context**: `r.Context`, cancellation, request values, `TimeoutHandler`
- [ ] **12. Server settings**: `http.Server`, read, write and idle timeouts, `MaxHeaderBytes`, `ErrorLog`, `BaseContext`, `ConnState`
- [ ] **13. Graceful shutdown**: OS signals, `Shutdown` vs `Close`, `ErrServerClosed`
- [ ] **14. Streaming**: `Flusher`, `ResponseController`, server-sent events, trailers, `Hijacker`
- [ ] **15. HTTPS and HTTP/2**: `ListenAndServeTLS`, certificates, `Protocols`
- [ ] **16. Security**: CORS, `CrossOriginProtection`, security headers, request limits

### Client

- [ ] **17. HTTP client**: `Get`, `Post`, `NewRequestWithContext`, `Do`, closing the body, timeouts, redirects, cookie jar
- [ ] **18. Transport**: connection reuse, `RoundTripper`, proxies, retries

### Testing and tools

- [ ] **19. Tests**: `httptest.NewRecorder`, `httptest.NewServer`, testing handlers, middleware and clients
- [ ] **20. Related packages**: `httputil` (reverse proxy, request dumps), `httptrace`, `pprof`

### Final project

- [ ] **21. REST API**: CRUD, validation, middleware, graceful shutdown and tests, using only the standard library

**Next steps:** SQL database, then Gin.

## Progress

| Day | Topic | What I learned |
|-----|-------|----------------|
| 1 | [Hello server](./01-hello-server) | `HandleFunc`, `ListenAndServe` |
| 2 | [Json response](./02-json-response) | `json.NewEncoder`, `ResponseWriter.Header().Set()`, `Request.PathValue("")`, `http.Error(w, message, status code)` |
| 2 | [Json request](./03-json-request) | `json.NewDecoder`, `ResponseWriter.Header().Set()`, `w.WriteHeader(status code)` |
| 2 | [Delete request](./04-delete-request) | `DELETE` route, `slices.Delete`, `sync.Mutex`, `204 No Content` |
| 3 | [Put request](./05-put-request) | `PUT` route, title validation, locking the mutex in every handler that uses the notes |
| 3 | [Log middleware](./06-log-middleware) | `func(http.Handler) http.Handler`, `http.HandlerFunc`, `next.ServeHTTP`, `time.Since` |
| 3 | [Code partition](./07-code-partition) | splitting code into `main.go`, `handler.go` and `store.go`, handlers as struct methods, `slices.Clone` |

## How to run

You need [Go](https://go.dev/dl/) 1.27.4 or newer.

```bash
git clone https://github.com/newSomeUserName/go-net-http-study.git
cd go-net-http-study
```

### 01. Hello server

Start the server:

```bash
go run ./01-hello-server
```

Open http://localhost:8080/hello?name=Go in a browser, or run this in another terminal:

```bash
curl "http://localhost:8080/hello?name=Go"
```

Expected response:

```text
Hello, Go
```

Press `Ctrl+C` to stop the server.

### 02–07. Notes API

Lessons 02 to 07 build one notes API step by step. All of them use port 8080, so run one at a time. To start the latest version:

```bash
go run ./07-code-partition
```

| Method | Path | Description | Since lesson |
|--------|------|-------------|--------------|
| `GET` | `/ping` | Returns `pong` | 01 |
| `GET` | `/notes` | List all notes | 02 |
| `GET` | `/notes/{id}` | Get one note | 02 |
| `POST` | `/notes` | Create a note | 03 |
| `DELETE` | `/notes/{id}` | Delete a note | 04 |
| `PUT` | `/notes/{id}` | Update a note's title | 05 |

Notes are kept in memory, so changes are lost when the server stops. Lesson 07 starts with an empty list; lessons 02 to 06 start with three sample notes.

Example requests (Bash):

```bash
curl -X POST http://localhost:8080/notes -d '{"title":"Learn Go"}'
curl http://localhost:8080/notes
curl -X PUT http://localhost:8080/notes/1 -d '{"title":"Learn net/http"}'
curl -X DELETE http://localhost:8080/notes/1
```
