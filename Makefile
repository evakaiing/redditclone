build: 
	docker-compose up --build

clean:
	docker-compose down -v

rebuild: clean build


