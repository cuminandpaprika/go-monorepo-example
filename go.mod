module github.com/cuminandpaprika/go-monorepo-example

go 1.25.0

require (
	connectrpc.com/connect v1.18.1
	github.com/gorilla/mux v1.8.1
	google.golang.org/grpc v1.71.0
	google.golang.org/protobuf v1.36.4
)

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	modernc.org/libc v1.70.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.11.0 // indirect
)

require (
	github.com/akhenakh/goh3 v0.0.0-20260315153541-02d99f35fd29
	github.com/uber/h3-go/v4 v4.4.1
	github.com/ziprecruiter/h3-go v0.5.0
	golang.org/x/net v0.34.0 // indirect
	golang.org/x/sys v0.42.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250115164207-1a7da9e5054f // indirect
)

replace github.com/akhenakh/goh3 => ./third_party/goh3
