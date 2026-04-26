package database

import (
	"fmt"
	"log"
	"time"

	"job-vacancy-api/internal/config"
	"job-vacancy-api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect - Conectar ao banco de dados
func Connect(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)

	var err error
	
	// Configurar logger
	newLogger := logger.New(
		log.New(log.Writer(), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao banco de dados: %w", err)
	}

	// Configurar pool de conexões
	sqlDB, err := DB.DB()
	if err != nil {
		return nil, fmt.Errorf("falha ao obter conexao sql: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Conexão com banco de dados estabelecida com sucesso!")
	return DB, nil
}

// Migrate - Executar migrações
func Migrate(db *gorm.DB) error {
	log.Println("Iniciando migrações do banco de dados...")

	err := db.AutoMigrate(
		&models.Vacancy{},
		&models.Person{},
		&models.Skill{},
		&models.PersonSkill{},
		&models.Experience{},
		&models.Education{},
		&models.Resume{},
		&models.Application{},
	)
	if err != nil {
		return fmt.Errorf("falha ao executar migrações: %w", err)
	}

	// Criar índices adicionais
	err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_vacancies_status ON vacancies(status)`).Error
	if err != nil {
		log.Printf("Aviso: falha ao criar índice de status: %v", err)
	}

	err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_vacancies_company ON vacancies(company)`).Error
	if err != nil {
		log.Printf("Aviso: falha ao criar índice de empresa: %v", err)
	}

	err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_people_email ON people(email)`).Error
	if err != nil {
		log.Printf("Aviso: falha ao criar índice de email: %v", err)
	}

	log.Println("Migrações concluídas com sucesso!")
	return nil
}

// Close - Fechar conexão
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}