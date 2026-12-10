# Boards API

## `GET /boards`

Retrieves all available boards from the Boards DynamoDB table.

The request has no body, path parameters, or query parameters. All defined
responses use `application/json`.

Board creation, modification, deletion, and individual board retrieval are
outside the scope of this endpoint.

### Successful response

Returns `200 OK` with a `boards` array. Each board contains the required string
fields `board_id` and `board_name`.

```json
{
  "boards": [
    {
      "board_id": "music",
      "board_name": "Music"
    }
  ]
}
```

The endpoint returns all boards. Ordering is not guaranteed, and pagination and
sorting are not supported by this API contract.

### Empty results

An empty Boards table is a successful result. Return `200 OK` with an empty
array; never return `null` or `404` for an empty collection.

```json
{
  "boards": []
}
```

### Retrieval errors

If board retrieval fails, return `500 Internal Server Error` with the generic
error response below. Do not return partial results or expose internal error
details.

```json
{
  "error": "internal_server_error"
}
```

Unsupported routes and methods are outside this contract and will be handled
during API Gateway integration.
