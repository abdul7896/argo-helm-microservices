# User Service

The User Service handles user registration, authentication, and authorization for the e-commerce platform.

## Features

- User registration and login
- JWT token generation and validation
- Password hashing and security
- User profile management
- Role-based access control

## API Endpoints

- `POST /api/v1/users/register` - Register a new user
- `POST /api/v1/users/login` - Authenticate a user
- `GET /api/v1/users/profile` - Get user profile (authenticated)
- `PUT /api/v1/users/profile` - Update user profile (authenticated)
- `GET /api/v1/users/{id}` - Get user by ID (admin only)
- `GET /api/v1/users` - List users (admin only)

## Technologies

- Go
- PostgreSQL
- JWT for authentication
- bcrypt for password hashing