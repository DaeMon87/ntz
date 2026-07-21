# Ntz Music Library

## Requirements to run ✅
This long-running app uses ENV variables to at startup to (1) know where it's getting its config
from and (2) required AWS Region ID. The 2 ENV variables are: <br>

- `SECRET_NAME`<br>
- `AWS_REGION`<br>

Furthermore, you need the go-runtime installed on whichever entity is going to run the app - 
go `1.25` or above is required.

This app also host a webserver on port `8080`, so wherever you end up running it needs allow
this port traffic in and out. Port number can be configured in the application secret

## Build the app 🛠️

### Note on package vs file build
Since the DDD Template is used, one has to build a package and not just a single `.go` file. Thus
the command to build tkms-processing-service is:
```shell
go build -o tkms-processing-service  dpogroup.com/processing-service/cmd/cli
```

### Local Build
if you are running it locally (Dev Testing) you have to add the build tag `run_as_local`, 
as there is a `dev_main.go` file that loads the ENV variables from a local .env 
file, `.env.dev` in this case. So the command will be:

```shell
go build -tags run_as_local -o tkms-processing-service  dpogroup.com/processing-service/cmd/cli
```

### Other build params for deployment (in beta or prod)
Depending on where you plan to ultimately run this app, you also have to
specify CPU Architecture and OS by setting `GOOS` and `GOARCH`. For instance running this on
a Linux box with an ARM processor, the command will be:

```shell
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o tkms-processing-service dpogroup.com/processing-service/cmd/cli
```
### Docker build
This project also includes a dockerfile that could be built for hosting in our favorite container
host or orchestrator. Required ARG values to provide on build are:
- `AWS_ACCESS_KEY_ID`
- `AWS_ACCESS_KEY_SECRET`
- `AWS_REGION` (optional, default is set to `eu-west-1`)

So then to build the image you could use:
```shell
docker build \
-t tkms-processing-service \
--build-arg AWS_ACCESS_KEY_ID=<Key ID here> \
--build-arg AWS_ACCESS_KEY_SECRET=<Key Secret here> \
--build-arg SECRET_NAME=tkms/config .
```

## Run the app 🏃

### Local run
If you followed the local build command shown above, you can simply call:
```shell
go run ./tkms-processing-service
```
If you want to run it from your Goland IDE or any Jetbrains IDE with the golang plugin installed, 
you can set it up as follow:
![img.png](local_ide_run.png)

### Docker run
If you have built the image, you can simply run the app with
```shell
docker run -p 8081:8081 tkms-processing-service
```

## Infrastructure 🏭
The TKMS service is composed of a few applications, TKMS App being just one of them - Their general infrastructure 
(secrets, access policies, S3 buckets etc) are managed in the TKMS infrastructure project: 
https://code.directpay.online/processing-switch/services/tokenization-service/tkms-infrastructure

## API 🤝
Integrators (like PG) integrate into TKMS App and the TKMS App integrates into the Scheme Connectors.<br><br>
For the main TKMS App Integration see: https://directpayonline.atlassian.net/wiki/x/CwAK3w <br><br>
For the documenation on Connector integration, see https://directpayonline.atlassian.net/wiki/x/A4DZ3Q 
for payloads and https://directpayonline.atlassian.net/wiki/x/BQAN4 for flows and queues.
