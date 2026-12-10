# Frontend

The frontend uses Vite modes to switch between LocalStack and AWS API Gateway
without changing application code. API requests should use `apiUrl()` from
`src/config/api.ts` rather than hardcoded backend URLs.

## Configure an environment

Copy or edit the mode-specific files and set `VITE_API_BASE_URL` to the API
Gateway invoke URL for that environment:

- `.env.localstack.local` — the LocalStack API Gateway URL, including its stage
  or request path.
- `.env.aws.local` — the deployed AWS API Gateway URL, including its stage.

These files are local-only and are ignored by Git. The API Gateway URLs will be
available after the corresponding infrastructure is provisioned. Use
`.env.example` as a reference for the variable name.

## Run and build

Run the frontend against LocalStack:

```sh
npm run dev -- --mode localstack
```

Run it against AWS:

```sh
npm run dev -- --mode aws
```

Build either environment:

```sh
npm run build -- --mode localstack
npm run build -- --mode aws
```

The existing mock data remains available when no API URL is resolved. A call
to `apiUrl()` reports a configuration error if `VITE_API_BASE_URL` is missing or
invalid.
