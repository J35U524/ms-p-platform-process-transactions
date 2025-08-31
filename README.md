# ms-p-platform-process-transactions

This microservice exposes a single API that performs the following:

1. Uploads a transactions file and saves it to a mounted directory.
2. Reads and processes the transactions file from the mounted directory.
3. Sends the generated transaction report via email.

## MySQL Schema

- The accounts_db schema is used to connect to MySQL.

### Last Modified

- The change history can be viewed in the project's [CHANGELOG](./CHANGELOG.md) file.

### API RESOURCE

#### Endpoint: 

/api/private/v1/transactions/upload

#### Base URL:

- **AWS**

http://54.221.136.90

- **Local (Development)**

http://localhost

### Tools
* Go

### Prerequisites
You must have installed:

- Go 1.24.4
- Docker
- Docker compose

### Deploy

> [!IMPORTANT]
> For the correct deployment of the project, it is necessary to create the ***.env*** file. 
> For security reasons it is not included in the repository.
However, the [.env.example](./Docker/.env.example) file is provided, in which the environment variables used by the project are defined.

docker-compose -f quickstart.yml up -d

### Consumption

Swagger UI: The service has the Swagger UI web interface at the following URL:

- **AWS**

http://54.221.136.90/swagger/index.html

- **Local (Development)**

http://localhost/swagger/index.html

Postman: The project's collection is located within the postman folder.

### Test Data:

This project includes an example transactions file [file_txns.csv](./data/file_txns.csv) which can be used to test the API.

> [!IMPORTANT]  
> The example [file_txns.csv](./data/file_txns.csv) uses a dummy email address (`test.user@example.com`).  
> Replace it with a valid email address to receive the generated transaction report.

- **AWS**

```bash
  curl -X POST http://54.221.136.90/api/private/v1/transactions/upload \
  -F "file=@file_txns.csv"
```
- **Local (Development)**

```bash
curl -X POST http://localhost/api/private/v1/transactions/upload \
-F "file=@file_txns.csv"
```