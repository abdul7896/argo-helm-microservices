# Cart Service

The Cart Service manages shopping carts for users in the e-commerce platform.

## Features

- Add/remove items from cart
- Update item quantities
- Persist cart data
- Calculate totals

## API Endpoints

- `POST /api/v1/carts` - Create a new cart
- `GET /api/v1/carts/{id}` - Get cart contents
- `POST /api/v1/carts/{id}/items` - Add item to cart
- `PUT /api/v1/carts/{id}/items/{item_id}` - Update item quantity
- `DELETE /api/v1/carts/{id}/items/{item_id}` - Remove item from cart
- `DELETE /api/v1/carts/{id}` - Clear cart

## Technologies

- Go
- Redis (for cart storage)