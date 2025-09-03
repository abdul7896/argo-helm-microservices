# Payment Service

The Payment Service handles payment processing for the e-commerce platform.

## Features

- Process credit card payments
- Handle refunds
- Payment status tracking
- Integration with payment providers (Stripe, PayPal, etc.)

## API Endpoints

- `POST /api/v1/payments` - Process a payment
- `GET /api/v1/payments/{id}` - Get payment details
- `POST /api/v1/payments/{id}/refund` - Refund a payment
- `GET /api/v1/payments` - List payments (with filtering)

## Technologies

- Go
- PostgreSQL
- Stripe API / PayPal SDK