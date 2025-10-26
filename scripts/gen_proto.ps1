# PowerShell script to generate Go code from Protocol Buffers definition

$protocPath = "C:\Users\thang\Downloads\protoc-33.0-win64\bin\protoc.exe"
$protoFile = "proto/service.proto"
$outputDir = "internal/grpc"

& $protocPath --go_out=$outputDir --go-grpc_out=$outputDir $protoFile

Write-Host "Protocol Buffers code generated successfully."