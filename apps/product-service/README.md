# Product Service

The Product Service manages the product catalog for the e-commerce platform.

## Features

- Product CRUD operations
- Category management
- Product search and filtering
- SKU management

## API Endpoints

- `POST /api/v1/products` - Create a new product (admin only)
- `GET /api/v1/products` - List products with filtering and pagination
- `GET /api/v1/products/{id}` - Get product by ID
- `PUT /api/v1/products/{id}` - Update product (admin only)
- `DELETE /api/v1/products/{id}` - Delete product (admin only)
- `GET /api/v1/categories` - List categories
- `POST /api/v1/categories` - Create category (admin only)

## Technologies

- Go
- PostgreSQL
- Elasticsearch (for search)