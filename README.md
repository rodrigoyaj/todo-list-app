# Todo List App

This project was created as part of an online Go course in order to practice core Go concepts and basic web development.

## Concepts Practiced

- Go syntax and basic language concepts  
- Data types  
- Variable scope  
- Arrays and slices  
- Loops  
- Functions  
- HTTP endpoints  
- Starting a web server with Go  

## Project Description

This is a simple web application written in Go that starts an HTTP server and exposes two endpoints:

- `/hello` → returns a welcome message  
- `/tasks` → returns a predefined list of tasks  

## Endpoints

### Hello endpoint

```text
GET /hello
```

Response:

```text
Hello user. Welcome to our Todo list App!
```

### Tasks endpoint

```text
GET /tasks
```

Response:

```text
1. Watch Go crash course.
2. Watch a Go full course.
3. Reward yourself with a donut.
```

## Run the Project

```bash
go run main.go
```

The server will start on:

```text
http://localhost:8080
```

## Example URLs

```text
http://localhost:8080/hello
http://localhost:8080/tasks
```

## Notes

This project uses only Go standard library packages, mainly `net/http`, without external dependencies.
