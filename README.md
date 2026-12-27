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
| 2 | [Json response](./02-json-response) | `json.NewEncoder`, `ResponseWriter.Header().Set()`, `Request.PathValue("")`, http.Error(io.Writer,description, status code)|
| 2 | [Json request](./03-json-request) | `json.NewDecoder`, `ResponseWriter.Header().Set()`, `w.WriteHeader(status code)` |

## How to run

You need [Go](https://go.dev/dl/) 1.25 or newer.

```bash
git clone https://github.com/newSomeUserName/go-net-http-study.git
cd go-net-http-study
```

### 01. Hello server

Start the server:

```bash
go run ./01-hello-server
```

Open http://localhost:8080 in a browser, or run this in another terminal:

```bash
curl http://localhost:8080
```

Expected response:

```text
Hello, Go!
```

Press `Ctrl+C` to stop the server.
