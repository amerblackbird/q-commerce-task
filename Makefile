.PHONY: run
run:
	docker-compose up -d

.PHONY: rebuild-product-service
re-prods-serv:
	docker-compose up --build -d products-service