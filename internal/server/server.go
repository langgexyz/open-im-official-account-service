package server

import (
	"github.com/gin-gonic/gin"
	"github.com/langgexyz/open-im-official-account-service/internal/config"
	"github.com/langgexyz/open-im-official-account-service/internal/handler"
	"github.com/langgexyz/open-im-official-account-service/internal/openim"
)

type Server struct {
	cfg    *config.Config
	engine *gin.Engine
}

func New(cfg *config.Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	openimClient := openim.NewClient(cfg.OpenIMAPIAddr, cfg.OpenIMAdminToken, cfg.MinIOInternalAddr)
	publishHandler := handler.NewPublishHandler(openimClient)

	r.POST("/biz/articles/publish", publishHandler.Publish)

	return &Server{cfg: cfg, engine: r}
}

func (s *Server) Run() error {
	return s.engine.Run(s.cfg.ListenAddr)
}
