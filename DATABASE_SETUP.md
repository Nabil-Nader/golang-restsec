# Database Setup Guide

## Prerequisites

- MySQL 8.0 or higher installed
- MySQL server running

## Setup Steps

### 1. Install MySQL (if not already installed)

**macOS (using Homebrew):**
```bash
brew install mysql
brew services start mysql
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install mysql-server
sudo systemctl start mysql
sudo systemctl enable mysql
```

**Windows:**
Download and install from [MySQL official website](https://dev.mysql.com/downloads/mysql/)

### 2. Create Database

Connect to MySQL as root:
```bash
mysql -u root -p
```

Create the database:
```sql
CREATE DATABASE golang_restsec;
CREATE USER 'golang_user'@'localhost' IDENTIFIED BY 'golang_password';
GRANT ALL PRIVILEGES ON golang_restsec.* TO 'golang_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 3. Configure Environment Variables

Copy the example environment file:
```bash
cp .env.example .env
```

Update `.env` with your database credentials:
```env
# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=golang_user
DB_PASSWORD=golang_password
DB_NAME=golang_restsec
DB_CHARSET=utf8mb4
DB_PARSE_TIME=true
DB_LOC=Local

# Database Connection Pool
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=3600
```

### 4. Run the Application

The application will automatically create the necessary tables using GORM's auto-migration feature:

```bash
go run main.go
```

You should see:
```
✅ Database connected successfully
🔄 Running database migrations...
✅ Database migrations completed
🚀 Server starting on port 8080
```

## Database Schema

The application creates the following tables:

### Users Table
```sql
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    deleted_at DATETIME(3) NULL,
    INDEX idx_users_deleted_at (deleted_at),
    INDEX idx_users_email (email)
);
```

### Addresses Table
```sql
CREATE TABLE addresses (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    type ENUM('home','work','shipping','billing') DEFAULT 'home',
    street VARCHAR(255) NOT NULL,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100) NOT NULL,
    zip_code VARCHAR(20) NOT NULL,
    country VARCHAR(100) NOT NULL DEFAULT 'USA',
    is_default BOOLEAN DEFAULT FALSE,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    deleted_at DATETIME(3) NULL,
    INDEX idx_addresses_deleted_at (deleted_at),
    INDEX idx_addresses_user_id (user_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE
);
```

## Troubleshooting

### Connection Issues

**Error: "Access denied for user"**
- Check your username and password in `.env`
- Ensure the user has proper privileges

**Error: "Unknown database"**
- Make sure you created the database: `CREATE DATABASE golang_restsec;`

**Error: "Connection refused"**
- Ensure MySQL server is running
- Check if MySQL is running on the correct port (default: 3306)

### Check MySQL Status

**macOS:**
```bash
brew services list | grep mysql
```

**Ubuntu/Debian:**
```bash
sudo systemctl status mysql
```

### Reset Database

If you need to reset the database:
```sql
DROP DATABASE golang_restsec;
CREATE DATABASE golang_restsec;
```

Then restart the application to recreate tables.

## Production Considerations

1. **Use environment-specific credentials**
2. **Enable SSL connections**
3. **Set up proper backup strategy**
4. **Configure connection pooling appropriately**
5. **Monitor database performance**
6. **Use database migrations for schema changes**

## Alternative Database Support

The application uses GORM, so you can easily switch to other databases:

**PostgreSQL:**
```bash
go get gorm.io/driver/postgres
```

**SQLite (for development):**
```bash
go get gorm.io/driver/sqlite
```

Update the database connection in `internal/database/connection.go` accordingly.