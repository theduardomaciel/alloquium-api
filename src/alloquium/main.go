package main

import (
    "context"
    "database/sql"
    "log"
    "net/http"
    "time"

    "github.com/theduardomaciel/alloquium/internal/auth"
    "github.com/theduardomaciel/alloquium/internal/cache"
    "github.com/theduardomaciel/alloquium/internal/config"
    "github.com/theduardomaciel/alloquium/internal/external"
    "github.com/theduardomaciel/alloquium/internal/httpapi"
    "github.com/theduardomaciel/alloquium/internal/repository"
    "github.com/theduardomaciel/alloquium/internal/service"
    "github.com/theduardomaciel/alloquium/internal/storage"
)

func main() {
    cfg := config.Load()
    if cfg.DatabaseURL == "" {
        log.Fatal("DATABASE_URL is required")
    }
    ctx := context.Background()

    db, err := sql.Open("pgx", cfg.DatabaseURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(30 * time.Minute)

    repo := repository.NewPostgres(db)

    cacheStore, err := cache.NewStore(cache.Config{
        Provider: cfg.CacheProvider,
        URL:      cfg.CacheURL,
    })
    if err != nil {
        log.Fatal(err)
    }

    imageStore, err := storage.NewImageStore(ctx, storage.Config{
        Provider:        cfg.ObjectStoreProvider,
        Endpoint:        cfg.ObjectStoreEndpoint,
        Region:          cfg.ObjectStoreRegion,
        Bucket:          cfg.ObjectStoreBucket,
        AccessKeyID:     cfg.ObjectStoreAccessKeyID,
        SecretAccessKey: cfg.ObjectStoreSecretKey,
        PublicBaseURL:   cfg.ObjectStorePublicBaseURL,
    })
    if err != nil {
        log.Printf("Object store disabled: %v", err)
        imageStore = storage.NewNoopStore()
    }

    jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAccessTTL)
    oauthClient := auth.NewOAuthClient(cfg.OAuthGoogleClientID, cfg.OAuthGoogleClientSecret, cfg.OAuthGithubClientID, cfg.OAuthGithubClientSecret, cfg.OAuthRedirectBaseURL)
    authService := service.NewAuthService(repo, jwtManager, oauthClient, cfg.RefreshTokenTTL, cfg.RefreshGraceWindow)

    mediaService := service.NewMediaService(
        repo,
        cacheStore,
        imageStore,
        external.NewTMDBClient(cfg.TMDBApiKey),
        external.NewIGDBClient(cfg.IGDBClientID, cfg.IGDBClientSecret),
    )

    reviewService := service.NewReviewService(repo)
    rankingService := service.NewRankingService(repo)
    friendService := service.NewFriendService(repo)
    userService := service.NewUserService(repo)

    handlers := &httpapi.Handlers{
        AuthService:    authService,
        MediaService:   mediaService,
        ReviewService:  reviewService,
        RankingService: rankingService,
        FriendService:  friendService,
        UserService:    userService,
        JWTManager:     jwtManager,
    }

    router := httpapi.NewRouter()
    router.Handle("GET /health", func(w http.ResponseWriter, r *http.Request) {
        httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
    })

    router.Handle("POST /auth/register", handlers.Register)
    router.Handle("POST /auth/login", handlers.Login)
    router.Handle("POST /auth/refresh", handlers.Refresh)
    router.Handle("POST /auth/logout", handlers.Logout)
    router.Handle("GET /auth/oauth/{provider}/login", handlers.OAuthLogin)
    router.Handle("GET /auth/oauth/{provider}/callback", handlers.OAuthCallback)

    router.Handle("GET /search", handlers.SearchMedia)
    router.Handle("GET /media/{id}", handlers.GetMedia)
    router.Handle("GET /me", httpapi.WithAuth(jwtManager, handlers.GetMe))
    router.Handle("POST /reviews", httpapi.WithAuth(jwtManager, handlers.CreateReview))
    router.Handle("POST /friends/request", httpapi.WithAuth(jwtManager, handlers.RequestFriend))
    router.Handle("POST /friends/accept", httpapi.WithAuth(jwtManager, handlers.AcceptFriend))
    router.Handle("GET /friends", httpapi.WithAuth(jwtManager, handlers.ListFriends))
    router.Handle("GET /rankings", httpapi.WithAuth(jwtManager, handlers.GetRanking))
    router.Handle("POST /rankings", httpapi.WithAuth(jwtManager, handlers.SetRanking))

    server := &http.Server{
        Addr:              cfg.HTTPAddr,
        Handler:           router,
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Printf("API listening on %s", cfg.HTTPAddr)
    if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatal(err)
    }
