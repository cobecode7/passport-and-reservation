# Professional Passport Management System

A comprehensive and customizable Go web application for managing passport applications and related services. This system can be easily adapted for other document management purposes such as visas, licenses, etc.

## Features

- **RESTful API**: Complete CRUD operations for passport records
- **User Authentication**: JWT-based authentication system
- **File Upload**: Secure document upload with validation
- **Search & Filter**: Advanced search capabilities
- **Responsive UI**: Mobile-friendly interface
- **Customizable**: Easy to adapt for different document types
- **Docker Support**: Containerized deployment
- **Database Integration**: PostgreSQL/MySQL support

## Prerequisites

- Go 1.21+
- Docker and Docker Compose (optional, for containerized deployment)
- PostgreSQL or MySQL (if not using Docker)

## Installation

### Method 1: Local Development

1. Clone the repository:
```bash
git clone <repository-url>
cd passport-web-app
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
| `DATABASE_URL` | Database connection string | `postgresql://...` |
| `JWT_SECRET` | JWT signing key | `default_secret_...` |
| `APP_NAME` | Application name | `Professional Management System` |
| `APP_LOGO` | Logo path | `/static/images/logo.png` |
| `APP_COLOR` | Primary color | `#007bff` |
| `MAX_FILE_SIZE` | Max upload size (bytes) | `10485760` (10MB) |
| `UPLOAD_PATH` | Upload directory | `./uploads` |
| `MODULE` | Module type (passport, visa, etc.) | `passport` |
| `CUSTOM_FIELDS` | Additional custom fields | `` |

Example: `CUSTOM_FIELDS=visa_type=Tourist,processing_time=15_days`

## API Endpoints

- `GET /api/passports` - Get all passports
- `POST /api/passports` - Create a new passport
- `GET /api/passports/{id}` - Get passport by ID
- `PUT /api/passports/{id}` - Update passport
- `DELETE /api/passports/{id}` - Delete passport
- `GET /api/passports/search?q={query}` - Search passports

## Web Interface

The application provides a complete web interface with:

- Dashboard with key metrics
- Passport list with search and filtering
- Create new passport form
- Passport details view
- User authentication

## Customization

This application can be easily customized for different document management needs:

1. **Change the module type**: Set `MODULE=visa` for visa management
2. **Add custom fields**: Use `CUSTOM_FIELDS` environment variable
3. **Update branding**: Modify `APP_NAME`, `APP_LOGO`, and `APP_COLOR`
4. **Extend models**: Modify the Passport model to add domain-specific fields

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