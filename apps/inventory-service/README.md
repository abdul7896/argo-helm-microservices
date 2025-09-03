# Inventory Service

The Inventory Service manages stock levels and warehouse operations for the e-commerce platform.

## Features

- Track stock levels for products
- Reserve stock for orders
- Update inventory levels
- Warehouse management

## API Endpoints

- `GET /api/v1/inventory/{product_id}` - Get stock level for a product
- `POST /api/v1/inventory/{product_id}/reserve` - Reserve stock for an order
- `POST /api/v1/inventory/{product_id}/release` - Release reserved stock
- `PUT /api/v1/inventory/{product_id}` - Update stock level
- `GET /api/v1/inventory` - List all inventory items

## Technologies

- Go
- PostgreSQL
- Redis (for caching)