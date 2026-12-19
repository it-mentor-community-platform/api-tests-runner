# https://just.systems

default:
    docker compose up -d --build 
    docker logs test-runner -f | jq

post url project="CURRENCY_EXCHANGE":
    curl -X POST "http://localhost:8080/api/api-tests-runner/tests" \
    -H "Content-Type: application/json" \
    -H "Authorization: $REST_API_KEY" \
    -d '{ "deploy_base_url": "{{url}}", "project_name": "{{project}}" }' | jq

all id:
    curl -X GET "http://localhost:8080/api/api-tests-runner/tests/{{id}}" -H "Authorization: $REST_API_KEY" | jq

failed id:
    curl -X GET "http://localhost:8080/api/api-tests-runner/tests/{{id}}" -H "Authorization: $REST_API_KEY" | jq '.report[] | select(.status == "FAILED")'

skipped id:
    curl -X GET "http://localhost:8080/api/api-tests-runner/tests/{{id}}" -H "Authorization: $REST_API_KEY" | jq '.report[] | select(.status == "SKIPPED")'

docs:
    curl -X GET "http://localhost:8080/api/api-tests-runner/v3/api-docs" -H "Authorization: $REST_API_KEY" | jq

gen-docs:
    swag init -g ./cmd/main.go --v3.1
