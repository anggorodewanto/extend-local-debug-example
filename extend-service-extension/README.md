# extend-service-extension-go

```mermaid
flowchart LR
   CL[Game Client]
   subgraph "Extend Service Ext. App"
   GW["gRPC Gateway"]
   SV["gRPC Server"]
   end
   CL --- GW
   GW --- SV
```

`AccelByte Gaming Services` (AGS) capabilities can be enhanced using
`Extend Service Extension` apps. An `Extend Service Extension` app is a RESTful
web service created using a stack that includes a `gRPC Server` and the
[gRPC Gateway](https://github.com/grpc-ecosystem/grpc-gateway?tab=readme-ov-file#about).

## Overview

This repository provides a project template for an `Extend Service Extension`
app written in `Go`. It includes a simple Hello endpoint as a starting point. It comes
with built-in instrumentation for observability, ensuring that metrics, traces,
and logs are available upon deployment.

You can clone this repository to begin developing your own
`Extend Service Extension` app. Simply modify this project by defining your
endpoints in `service.proto` file and implementing the handlers for those
endpoints.

## Project Structure

Customizing your Extend Service Extension app involves modifying the `service.proto` and `myService.go` files. The app initializes key components, such as the gRPC server, in `main.go`. When a request is made to the RESTful endpoint, the gRPC gateway handles it and forwards it to the corresponding gRPC method. Before `myService.go` executes any custom logic based on the request, the `authServerInterceptor.go` first verifies that the request has the necessary access token and authorization.

```shell
.
├── main.go   # App starts here
├── pkg
│   ├── common
│   │   ├── authServerInterceptor.go    # gRPC server interceptor for access token authentication and authorization
│   │   ├── ...
│   ├── pb    # gRPC stubs generated from gRPC server protobuf
│   │   └── ...
│   ├── proto
│   │   ├── service.proto     # gRPC server protobuf with additional options for exposing as RESTful web service
│   │   └── ...
│   ├── service
│   │   ├── myService.go      # gRPC server implementation containing the custom logic
│   │   └── ...
│   └── ...
└── ...
```

## Prerequisites

- Docker (Docker Desktop 4.30+/Docker Engine v23.0+)
- Go v1.24+
- Make

## Setup

1. Create a docker compose `.env` file by copying the content of [.env.template](.env.template) file.

2. Fill in the required environment variables in `.env` file:

   ```
   AB_BASE_URL='http://test.accelbyte.io'    # Your environment's domain Base URL
   AB_CLIENT_ID='xxxxxxxxxx'                 # Your OAuth Client ID
   AB_CLIENT_SECRET='xxxxxxxxxx'             # Your OAuth Client Secret
   AB_NAMESPACE='xxxxxxxxxx'                 # Your Namespace ID
   PLUGIN_GRPC_SERVER_AUTH_ENABLED=true      # Enable or disable access token validation
   BASE_PATH='/service'                      # The base path used for the app
   ```

## Building

To build this app, use the following command.

```shell
make build
```

## Running

To (build and) run this app in a container, use the following command.

```shell
docker compose up --build
```

## Testing

The REST API service can be tested by opening Swagger UI at `http://localhost:8000/service/apidocs/`.

To authorize requests in Swagger UI:
1. Click on "Authorize" button
2. Input "Bearer <access_token>" in the Value field
3. Click "Authorize" to save

## Deploying

After completing testing, deploy your app to `AccelByte Gaming Services`:

1. **Create an Extend Service Extension app** in the Admin Portal

2. **Build and Push the Container Image**

   ```
   extend-helper-cli image-upload --login --namespace <namespace> --app <app-name> --image-tag v0.0.1
   ```

3. **Deploy the Image** from the App Detail page

## Next Step

Proceed by modifying this `Extend Service Extension` app template to implement your own custom logic. For more details, see [here](https://docs.accelbyte.io/gaming-services/services/extend/service-extension/customize-service-extension-app/).
