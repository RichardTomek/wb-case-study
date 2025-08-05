# Whalebone Case Study - Richard Tomek
## Command set

#### 1. To run the binary use the code below which defines also ENV variables needed
PORT=8080 DB_PATH=case.db ./main 

#### 2. If you want to rebuild the binary use
go build -o main

#### 3. To run the integration test
go test -v

#### 4. To build the docker image use
docker build --tag docker-wb-case .

#### 5. To run it 
docker run -p 8080:8080 docker-wb-case