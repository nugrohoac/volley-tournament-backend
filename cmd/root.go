package cmd

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"

	matchSvc "github.com/nugrohoac/volley-tournament-backend/application/match/service"
	tourSvc "github.com/nugrohoac/volley-tournament-backend/application/tournament/service"
	matchRepo "github.com/nugrohoac/volley-tournament-backend/infrastructure/store/repository/match"
	tourRepo "github.com/nugrohoac/volley-tournament-backend/infrastructure/store/repository/tournament"
)

var (
	dsnMysql string

	PortApp = "7070"
	Address string

	configPath *string

	tournamentRepo    tourRepo.Repository
	TournamentService tourSvc.Service

	matchRepository matchRepo.Repository
	MatchService    matchSvc.Service
)

func init() {
	initEnv()
	initApp()
}

func initApp() {
	db, err := newMySQL(dsnMysql)
	if err != nil {
		log.Fatalln("Error init database connection : ", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalln("failed connect postgres : ", err)
	}

	tournamentRepo = tourRepo.NewRepository(db)
	TournamentService = tourSvc.New(tournamentRepo)

	matchRepository = matchRepo.NewRepository(db)
	MatchService = matchSvc.New(matchRepository)
}

func initEnv() {
	configPath = flag.String("config-path", ".", "config path")

	flag.Parse()

	viper.AutomaticEnv()
	viper.SetConfigType("env")
	viper.SetConfigName(".env")
	viper.AddConfigPath(*configPath)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalln(err)
	}

	timezone := "UTC"
	if tz := viper.GetString("timezone"); tz != "" {
		timezone = tz
	}

	dsnMysql = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=%s",
		viper.GetString("mysql_user"),
		viper.GetString("mysql_password"),
		viper.GetString("mysql_host"),
		viper.GetString("mysql_port"),
		viper.GetString("mysql_database"),
		url.QueryEscape(timezone),
	)

	// Format: viper.BindEnv("<key_di_viper_atau_env>", "<nama_var_di_OS>")
	_ = viper.BindEnv("app_port", "APP_PORT")

	// Saat dipanggil, Viper akan mengecek OS env "APP_PORT" dulu.
	// Jika "APP_PORT" tidak ada di OS, barulah ia mengambil "PORT_APP" dari .env
	if portApp := viper.GetInt("app_port"); portApp != 0 {
		PortApp = strconv.Itoa(portApp)
	}

	host := viper.GetString("app_host")
	if host == "" {
		host = "127.0.0.1"
	}

	Address = net.JoinHostPort(host, PortApp)
}

func newMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql: %w", err)
	}

	// Connection pool settings (adjust based on traffic)
	db.SetMaxOpenConns(25)                 // Max simultaneous open connections
	db.SetMaxIdleConns(25)                 // Max idle connections kept alive
	db.SetConnMaxLifetime(5 * time.Minute) // Recycle connections before MySQL closes them

	// Actually test the connection with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}

	return db, nil
}
