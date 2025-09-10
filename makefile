
nats:
	sudo docker run --name nats-9dot -p 4222:4222 -d nats:latest -js

nats-start:
	sudo docker start nats-9dot -js

nats-stop:
	sudo docker stop nats-9dot

build:
	sudo docker build -t file-uploader:latest .
