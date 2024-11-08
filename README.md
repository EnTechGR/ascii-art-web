# ASCII Art Web

## Description
ASCII Art Web is a web server that lets you generate ASCII art from text input using different banners (fonts). Users can input text, select a banner style, and see the ASCII art representation on the web.

## Authors
- Your Name

## Usage
To run the server:
```bash
go run main.go
```

## HTTP status codes
```
<curl -i http://localhost:8080/> //Status 200 OK
<curl -i http://localhost:8080/> //Status 200 OK
<curl -X POST -d "banner=standard" http://localhost:8080/ascii-art -i> //Status 400 Bad Request
<curl -X POST -d "text=Hello&banner=heroe" http://localhost:8080/ascii-art -i>
```