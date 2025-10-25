
go mod init example.com/hello

go run main.go

go build -o go-server
./go-server

docker build -t ashish403/go-cicd:latest .
docker compose down && docker compose up