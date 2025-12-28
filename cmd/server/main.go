package main

import (
	"fmt"
	"net/http"
	"rohail/auth/internal/api/handler"
	"rohail/auth/internal/api/middleware"
	"rohail/auth/internal/config"
	"rohail/auth/internal/database"
	"rohail/auth/internal/repository"
	"rohail/auth/internal/services/post"
	"rohail/auth/internal/services/session"
	"rohail/auth/internal/services/user"
	"rohail/auth/internal/validator"
)

func main() {

	config := config.Load()
	isCookieSecure := config.Environment == "production"

	db := database.Init(config.DatabaseConnection)
	validator.Init()
	// root router
	rootMux := http.NewServeMux()

	rootMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello world!")
	})

	userRepository := repository.NewUserRepository(db)
	sessionRepository := repository.NewSessionRepository(db)
	userService := user.NewService(userRepository, sessionRepository, config.Session)
	userHandler := handler.NewUserHandler(userService, isCookieSecure)

	postRepository := repository.NewPostRepository(db)
	postService := post.NewService(postRepository)
	postHandler := handler.NewPostHandler(postService)

	sessionService := session.NewService(sessionRepository, config.Session)

	rootMux.HandleFunc("/api/signup", userHandler.Signup)
	rootMux.HandleFunc("/api/login", userHandler.Login)

	// sub router for protected routes
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/api/posts", postHandler.CreateOrGetPost)
	protectedMux.HandleFunc("/api/posts/{id}", postHandler.SinglePost)

	authMiddleware := middleware.Authentication(sessionService)
	rootMux.Handle("/api/", authMiddleware(protectedMux))
	fmt.Println("Server listening...")
	http.ListenAndServe(":8080", middleware.EnableCors(rootMux))
}
