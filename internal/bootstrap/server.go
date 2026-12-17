package bootstrap

import (
	"log"
	"net"
	"net/http"

	"remath/config"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

// настраиваем преобразование между JSON и Protobuf
func Gateway() *runtime.ServeMux {
	return runtime.NewServeMux(
		runtime.WithMarshalerOption(
			runtime.MIMEWildcard,
			&runtime.JSONPb{
				MarshalOptions: protojson.MarshalOptions{
					UseProtoNames:   true,
					EmitUnpopulated: true,
				},
			},
		),
	)
}

// запускаем gRPC и HTTP-серверы одного микросервиса
func Run(
	name string,
	cfg config.Config,
	server *grpc.Server,
	gateway http.Handler,
) error {

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}

	// gRPC работает параллельно с HTTP
	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()

	log.Println(name, cfg.HTTPAddr, cfg.GRPCAddr)

	return http.ListenAndServe(cfg.HTTPAddr, http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			// разрешаем запросы из Swagger UI
			w.Header().Set(
				"Access-Control-Allow-Origin",
				"http://localhost:8080",
			)

			if r.Method == "OPTIONS" {
				w.Header().Set(
					"Access-Control-Allow-Headers",
					"Content-Type",
				)

				w.Header().Set(
					"Access-Control-Allow-Methods",
					"GET, POST, PUT, PATCH, DELETE, OPTIONS",
				)

				w.WriteHeader(http.StatusNoContent)
				return
			}

			// отдаем описание API для Swagger
			if r.URL.Path == "/swagger.json" {
				path := "internal/pb/swagger/" +
					name + "_api/" + name + ".swagger.json"

				http.ServeFile(w, r, path)
				return
			}

			gateway.ServeHTTP(w, r)
		},
	))
}
