# подключаем инструменты генерации Go
$env:Path += ";$(go env GOPATH)\bin"

# переходим в корень проекта
Set-Location "$PSScriptRoot\.."

# создаем папку для документации
New-Item -ItemType Directory -Path "internal/pb/swagger" -Force

# генерируем Go-модели, gRPC, Gateway и Swagger
protoc -I api `
    "--go_out=paths=source_relative:internal/pb" `
    "--go-grpc_out=paths=source_relative:internal/pb" `
    "--grpc-gateway_out=paths=source_relative:internal/pb" `
    "--openapiv2_out=json_names_for_fields=false:internal/pb/swagger" `
    api/explanations_api/explanations.proto `
    api/collections_api/collections.proto

if ($LASTEXITCODE -ne 0) {
    throw "Protobuf generation failed"
}