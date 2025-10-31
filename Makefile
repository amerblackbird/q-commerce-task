.PHONY: run
run:
	docker-compose up -d

.PHONY: rebuild-product-service
re-prods-serv:
	docker-compose up --build -d products-service

.PHONY: rebuild-inventory-service
re-inv-serv:
	docker-compose up --build -d inventory-service

.PHONY: down
down:
	docker-compose down
