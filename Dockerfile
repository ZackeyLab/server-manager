FROM golang:1.27.5

WORKDIR /app

EXPOSE 8080

CMD ["go", "run", "."]