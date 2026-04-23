package routers

import (
	"os" // Xóa bỏ "fmt" vì không dùng
	
	"github.com/fdhhhdjd/Go_Secure_Auth_Pro/configs/common/constants"
	"github.com/fdhhhdjd/Go_Secure_Auth_Pro/configs/common/utils"
	_ "github.com/fdhhhdjd/Go_Secure_Auth_Pro/docs/swagger"
	"github.com/fdhhhdjd/Go_Secure_Auth_Pro/global"
	controllers "github.com/fdhhhdjd/Go_Secure_Auth_Pro/internal/controllers" // Đặt bí danh controllers
	"github.com/fdhhhdjd/Go_Secure_Auth_Pro/internal/middlewares"
	repo "github.com/fdhhhdjd/Go_Secure_Auth_Pro/migrations/repo" // Đặt bí danh repo để máy không hiểu nhầm là migrations
	"github.com/fdhhhdjd/Go_Secure_Auth_Pro/response"
	telegram "github.com/fdhhhdjd/Go_Secure_Auth_Pro/third_party/telegram" // Đặt bí danh telegram
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter() *gin.Engine {
	nodeEnv := os.Getenv("ENV")
	if nodeEnv != constants.DevEnvironment {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	r.GET("/docs/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// LƯU Ý QUAN TRỌNG: Kiểm tra xem trong file internal/global/global.go 
	// biến database tên là Mdb hay Db hay DB. 
	// Nếu lỗi "undefined: global.Mdb" vẫn còn, hãy đổi Mdb thành Db hoặc DB ở dòng dưới.
	queries := repo.New(global.Mdb) 
	preschoolController := controllers.NewPreschoolController(queries)

	r.GET("/ping", controllers.Pong)

	// Kiểm tra Telegram (Dùng bí danh telegram đã đặt ở trên)
	telegram.PingTelegram(global.Cfg.Telegram.BotToken)

	r.Use(middlewares.IPBlackList())
	r.Use(middlewares.CORSMiddleware())
	r.Use(middlewares.SecurityHeadersMiddleware())
	r.Use(middlewares.HeadersMiddlewares())
	r.Use(middlewares.RequestSizeLimiter(1 << 20))
	r.Use(middlewares.RateLimiter(5, 10))
	r.Use(middlewares.RequestLoggingMiddleware())
	r.Use(middlewares.PathTraversalMiddleware())
	r.Use(middlewares.ContentTypeValidationMiddleware())
	r.Use(middlewares.SanitizeParamsMiddleware())

	v1 := r.Group("/v1")
	{
		preschool := v1.Group("/preschool")
		{
			preschool.POST("/students", utils.AsyncHandler(preschoolController.CreateStudent))
		}

		auth := v1.Group("/auth")
		{
			auth.GET("/veri-account", utils.AsyncHandler(controllers.VerificationAccount))
			auth.POST("/register", utils.AsyncHandler(controllers.Register))
			auth.POST("/resend-link-verification", utils.AsyncHandler(controllers.ResendVerificationLink))
			auth.POST("/login-identifier", utils.AsyncHandler(controllers.LoginIdentifier))
			auth.POST("/login-social", utils.AsyncHandler(controllers.LoginSocial))
			auth.POST("/forget", utils.AsyncHandler(controllers.ForgetPassword))
			auth.POST("/reset-password", utils.AsyncHandler(controllers.ResetPassword))
			auth.POST("/verify-otp", utils.AsyncHandler(controllers.VerificationOtp))
		}

		user := v1.Group("/user")
		{
			user.Use(middlewares.AuthorizationMiddleware())
			user.GET("/logout", utils.AsyncHandler(controllers.LogoutUser))
			user.GET("/profile/:id", utils.AsyncHandler(controllers.GetProfileUser))
			user.POST("/update-profile", utils.AsyncHandler(controllers.UpdateProfile))
		}
	}

	r.NoRoute(NotFound())
	r.Use(ServiceUnavailable())
	return r
}

func NotFound() gin.HandlerFunc {
	return func(c *gin.Context) { response.NotFoundError(c, response.ErrCodeResourceNotFound) }
}

func ServiceUnavailable() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 { response.ServiceUnavailable(c, response.ErrCodeServiceUnavailable) }
	}
}