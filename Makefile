APP_NAME=ofshare
VERSION?=1.0.0

.PHONY: build run clean docker

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(APP_NAME) .

build-local:
	go build -o $(APP_NAME) .

run: build-local
	./$(APP_NAME)

clean:
	rm -f $(APP_NAME) ofshare.db
	rm -rf uploads/

docker:
	docker build -t $(APP_NAME):$(VERSION) .

docker-run:
	docker run -d --name $(APP_NAME) \
		-p 8080:8080 \
		-v $(PWD)/config.yaml:/app/config.yaml \
		-v $(PWD)/uploads:/app/uploads \
		-v $(PWD)/ofshare.db:/app/ofshare.db \
		$(APP_NAME):$(VERSION)
