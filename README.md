# Quarkus Knative Optimization Checker

A Go tool that analyzes Quarkus applications against Knative policies to identify optimization opportunities.

## Usage

```bash
go run main.go -code <path-to-quarkus-project> -policy policy.json
```

## Example

```bash
# Analyze a Quarkus project
go run main.go -code /path/to/my-quarkus-app -policy policy.json
```

## Policy Configuration

The policy.json file should contain your Knative scaling and resource requirements:

```json
{
  "minScale": 0,
  "maxScale": 5,
  "target": 5,
  "cpu": {
    "request": "100m",
    "limit": "500m"
  },
  "memory": {
    "request": "128Mi",
    "limit": "256Mi"
  }
}
```

## Analysis Categories

- **Startup**: Cold start optimization
- **Performance**: Resource utilization patterns
- **Health**: Health check implementation
- **Native**: Native compilation setup
- **Reactive**: Reactive programming patterns
- **Resources**: Memory and CPU optimization
