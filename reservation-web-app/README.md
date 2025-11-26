# Professional Reservation Management System

A comprehensive and customizable Go web application for managing reservations and bookings for any service or activity. This system can be easily adapted for hotels, restaurants, appointments, events, and more.

## Features

- **Reservation Management**: Complete CRUD operations for reservations
- **User Authentication**: JWT-based authentication system
- **File Upload**: Secure document upload with validation
- **Search & Filter**: Advanced search capabilities
- **Responsive UI**: Mobile-friendly interface with green theme
- **Customizable**: Easy to adapt for different reservation types
- **Docker Support**: Containerized deployment
- **Database Integration**: SQLite/PostgreSQL support

## Prerequisites

- Go 1.21+
- Docker and Docker Compose (optional, for containerized deployment)

## Installation

### Method 1: Local Development

1. Clone the repository:
```bash
git clone <repository-url>
cd reservation-web-app
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Run the application:
```bash
go run cmd/main.go
```

### Method 2: Docker

1. Build and run with Docker Compose:
```bash
docker-compose up --build
```

The application will be available at `http://localhost:8080`

## Configuration

The application is highly customizable through environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Application port | `8080` |
| `DATABASE_URL` | Database connection string | `sqlite3://reservations.db` |
| `JWT_SECRET` | JWT signing key | `your-super-secret-jwt-key...` |
| `APP_NAME` | Application name | `Professional Reservation System` |
| `APP_LOGO` | Logo path | `/static/images/logo.png` |
| `APP_COLOR` | Primary color | `#28a745` (green) |
| `MAX_FILE_SIZE` | Max upload size (bytes) | `10485760` (10MB) |
| `UPLOAD_PATH` | Upload directory | `./uploads` |
| `MODULE` | Module type (reservation, booking, appointment, etc.) | `reservation` |
| `CUSTOM_FIELDS` | Additional custom fields | `` |

Example: `CUSTOM_FIELDS=service_category=hotel,guest_limit=4`

## API Endpoints

- `GET /api/reservations` - Get all reservations
- `POST /api/reservations` - Create a new reservation
- `GET /api/reservations/{id}` - Get reservation by ID
- `PUT /api/reservations/{id}` - Update reservation
- `DELETE /api/reservations/{id}` - Delete reservation
- `GET /api/reservations/search?q={query}` - Search reservations

## Web Interface

The application provides a complete web interface with:

- Dashboard with key metrics
- Reservation list with search and filtering
- Create new reservation form
- Reservation details view
- User authentication

## Customization

This application can be easily customized for different reservation needs:

1. **Change the module type**: Set `MODULE=appointment` for appointment booking
2. **Add custom fields**: Use `CUSTOM_FIELDS` environment variable
3. **Update branding**: Modify `APP_NAME`, `APP_LOGO`, and `APP_COLOR`
4. **Extend models**: Modify the Reservation model to add domain-specific fields

## Security

- Passwords are hashed using bcrypt
- JWT tokens with expiration
- File upload validation (type and size)
- SQL injection protection through GORM
- CSRF protection (to be implemented in future versions)

## Deployment

### Production Deployment

For production deployment, ensure you:

1. Set a strong `JWT_SECRET`
2. Use HTTPS in production
3. Configure proper database credentials
4. Set appropriate file permissions
5. Implement proper logging and monitoring

### Kubernetes

A Kubernetes deployment configuration is included in the `k8s/` directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support, please open an issue in the repository or contact [your-email@example.com].