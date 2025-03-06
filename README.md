# Country Info Service

This is a RESTful web service built in Go that provides country information, historical population data, and API diagnostics.

## Features
- Retrieve general information about a country (`/countryinfo/v1/info/{countryCode}`)
- Retrieve historical population data (`/countryinfo/v1/population/{countryCode}`)
- Check API diagnostics and uptime (`/countryinfo/v1/status/`)

## Deployment
The service is deployed on Render and can be accessed via:
 **Render URL:** [https://cloud-tech-assignment-1.onrender.com](https://cloud-tech-assignment-1.onrender.com)

## Endpoints
| Endpoint | Description | Example |
|----------|------------|---------|
| `/countryinfo/v1/info/{countryCode}` | Get general country info | [/countryinfo/v1/info/no](https://cloud-tech-assignment-1.onrender.com/countryinfo/v1/info/no) |
| `/countryinfo/v1/population/{countryCode}` | Get historical population data | [/countryinfo/v1/population/no](https://cloud-tech-assignment-1.onrender.com/countryinfo/v1/population/no) |
| `/countryinfo/v1/status/` | Get API diagnostics and uptime | [/countryinfo/v1/status/](https://cloud-tech-assignment-1.onrender.com/countryinfo/v1/status/) |

##  Testing
Run the test suite:
```sh
go test ./handlers
