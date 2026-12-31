# Hanzi Market

Hanzi Market is a web forum for learners of the Chinese language. The forum houses many topics related to language learning, studying tips, Chinese culture, and more. Users will be able to interact through posts and comments, which will have a built-in Hanzi-to-Pinyin converter to ease the reading process for beginners. The app is inspired by Reddit and Stack Exchange, as well as my own struggles in learning the Chinese language.

## Features

- Topics, posts, and comments fully editable by the user using CRUD methods, provided they have the appropriate authorization.
- Upvote/downvote system for posts and comments, as well as being able to follow topics.
- Customizable interface, including but is not limited to: themes, language, simplified/traditional Chinese characters, …
- Hanzi-to-Pinyin visual tool to help beginners read posts and comments.

## Branches

- ```main``` - Main production branch

## Setup

Create ```.env``` and fill it in with the info required in ```.env.example``` (currently, the MariaDB database is hosted locally)

Then run:

```shell
go run cmd/server/main.go
```

## Schema

<img width="1268" height="891" alt="Chinese Forum Schema" src="https://github.com/user-attachments/assets/e2cafdbf-0d4f-4f56-8f4c-3333a984b2ca" />


## Navigating the code
This is the current file structure of the ```main``` branch.
```
./
├── cmd/
│   ├── server/
│   │   ├── main.go   
├── internal/
│   ├── api/   
│   ├── config/   
│   ├── dataaccess/      
│   ├── database/    
│   ├── handlers/       
│   ├── models/       
│   ├── router/       
│   ├── routes/       
├── pkg/        
│   ├── security/       
├── go.sum
└── go.mod
```

Main directories/files to note:
- `api` contains the standard Payload and Response structs used to send JSON back to the front-end.
- `config` loads the database settings from environment variables.
- `dataaccess` contains the functions that run queries the database's tables for data (e.g. Comments, Posts, Topics, ...)
- `database` sets up the connection to the MariaDB database.
- `handlers` contains the logic for each request, then calls the functions in `dataaccess` to return a response.
- `models` contains the struct definitions of the forum's data (e.g. Comments, Posts, Topics, ...)
- `router` creates the Chi router and applies middleware, such as CORS config.
- `routes` defines the API endpoints and maps each one to the appropriate handler.
- `pkg` contains reusable helper functions (e.g. password hashing, JWT creation, JWT verification, ...)

## Declaration of AI Use
Claude was only used for brainstorming ideas and learning the ins-and-outs of Go and other tools. **Otherwise, AI was not used for any of the programming.**


\
_Made with love,\
Khuat Dang Khoi_



