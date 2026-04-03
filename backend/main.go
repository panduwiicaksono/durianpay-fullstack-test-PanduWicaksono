package main

import (
	"database/sql"
	"log"
	"math/rand"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/api"
	"github.com/durianpay/fullstack-boilerplate/internal/config"
	ah "github.com/durianpay/fullstack-boilerplate/internal/module/auth/handler"
	ar "github.com/durianpay/fullstack-boilerplate/internal/module/auth/repository"
	au "github.com/durianpay/fullstack-boilerplate/internal/module/auth/usecase"
	ph "github.com/durianpay/fullstack-boilerplate/internal/module/payment/handler"
	pr "github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
	pu "github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
	srv "github.com/durianpay/fullstack-boilerplate/internal/service/http"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func main() {
	_ = godotenv.Load()

	db, err := sql.Open("sqlite", "dashboard.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		log.Fatal(err)
	}

	JwtExpiredDuration, err := time.ParseDuration(config.JwtExpired)
	if err != nil {
		panic(err)
	}

	userRepo := ar.NewUserRepo(db)
	paymentRepo := pr.NewPaymentRepo(db)

	authUC := au.NewAuthUsecase(userRepo, config.JwtSecret, JwtExpiredDuration)
	paymentUC := pu.NewPaymentUsecase(paymentRepo)

	authH := ah.NewAuthHandler(authUC)
	paymentH := ph.NewPaymentHandler(paymentUC)

	apiHandler := &api.APIHandler{
		Auth:    authH,
		Payment: paymentH,
	}

	server := srv.NewServer(apiHandler, config.OpenapiYamlLocation)

	addr := config.HttpAddress
	log.Printf("starting server on %s", addr)
	server.Start(addr)
}

func initDB(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS users (
	  id INTEGER PRIMARY KEY AUTOINCREMENT,
	  email TEXT NOT NULL UNIQUE,
	  password_hash TEXT NOT NULL,
	  role TEXT NOT NULL
	);`); err != nil {
		return err
	}
	if err := ensurePaymentsTable(db); err != nil {
		return err
	}
	// seed admin user if not exists
	var cnt int
	row := db.QueryRow("SELECT COUNT(1) FROM users")
	if err := row.Scan(&cnt); err != nil {
		return err
	}
	if cnt == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO users(email, password_hash, role) VALUES (?, ?, ?)", "cs@test.com", string(hash), "cs"); err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO users(email, password_hash, role) VALUES (?, ?, ?)", "operation@test.com", string(hash), "operation"); err != nil {
			return err
		}
	}

	row = db.QueryRow("SELECT COUNT(1) FROM payments")
	if err := row.Scan(&cnt); err != nil {
		return err
	}
	if cnt < 20 {
		if _, err := db.Exec("DELETE FROM payments"); err != nil {
			return err
		}
		if err := seedPayments(db, 24); err != nil {
			return err
		}
	}

	const dbLifetime = time.Minute * 5
	db.SetConnMaxLifetime(dbLifetime)
	return nil
}

func ensurePaymentsTable(db *sql.DB) error {
	var existingType string
	row := db.QueryRow(`SELECT type FROM pragma_table_info('payments') WHERE name = 'id'`)
	err := row.Scan(&existingType)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if existingType != "" && existingType != "TEXT" {
		if _, err := db.Exec("DROP TABLE IF EXISTS payments"); err != nil {
			return err
		}
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS payments (
	  id TEXT PRIMARY KEY,
	  merchant TEXT NOT NULL,
	  status TEXT NOT NULL,
	  amount TEXT NOT NULL,
	  created_at DATETIME NOT NULL
	);`)
	return err
}

func seedPayments(db *sql.DB, total int) error {
	merchantNames := []string{
		"Toko Maju Jaya",
		"Nusantara Mart",
		"Warung Kopi Senja",
		"Fresh Market Hub",
		"Urban Sneaker Co",
		"Rasa Bakery",
		"Luna Fashion House",
		"Gadget Point",
		"Meraki Home Living",
		"Ocean Mart",
		"Daily Needs Store",
		"Kopi Keluarga",
		"Bright Electronics",
		"Suka Furni",
		"Prima Stationery",
		"Sunrise Groceries",
		"North Apparel",
		"Happy Paws Petshop",
		"Dapur Bunda",
		"Green Choice Market",
	}
	statuses := []string{"completed", "processing", "failed"}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now()

	for i := 0; i < total; i++ {
		paymentID := uuid.NewString()
		merchant := merchantNames[rng.Intn(len(merchantNames))]
		status := statuses[rng.Intn(len(statuses))]
		amount := 50000 + rng.Intn(950000)
		createdAt := now.Add(-time.Duration(rng.Intn(30*24)) * time.Hour).Add(-time.Duration(rng.Intn(60)) * time.Minute)

		if _, err := db.Exec(
			"INSERT INTO payments(id, merchant, status, amount, created_at) VALUES (?, ?, ?, ?, ?)",
			paymentID,
			merchant,
			status,
			amount,
			createdAt.UTC().Format(time.RFC3339),
		); err != nil {
			return err
		}
	}

	return nil
}
