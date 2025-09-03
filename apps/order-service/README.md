# Order Service

The Order Service manages order processing and order history for the e-commerce platform.

## Features

- Create orders from shopping carts
- Order status tracking
- Order history management
- Payment integration

## API Endpoints

- `POST /api/v1/orders` - Create a new order
- `GET /api/v1/orders` - List orders (with filtering)
- `GET /api/v1/orders/{id}` - Get order details
- `PUT /api/v1/orders/{id}/status` - Update order status
- `GET /api/v1/orders/history` - Get user order history

## Technologies

- Go
- PostgreSQL
- Kafka (for event streaming)