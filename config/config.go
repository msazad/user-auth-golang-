// config/config.go
package config

import (
    "fmt"
    "os"

    "github.com/spf13/viper"
)

// LoadConfig reads configuration from app.yml
func LoadConfig() {
    viper.SetConfigName("app")
    viper.SetConfigType("yml")
    viper.AddConfigPath(".")

    // Read the config file
    if err := viper.ReadInConfig(); err != nil {
        fmt.Printf("Fatal error reading config file: %s\n", err)
        os.Exit(1)
    }

    // Verify all required configurations are present
    required := []string{
        "port",
        "database.user",
        "database.password",
        "database.host",
        "database.port",
        "database.dbname",
        "redis.host",
        "redis.port",
    }

    for _, key := range required {
        if !viper.IsSet(key) {
            fmt.Printf("Required config key missing: %s\n", key)
            os.Exit(1)
        }
    }

    // Optional: Print loaded configuration (useful for debugging)
    printConfig()
}

// printConfig prints the current configuration (safe for logging)
func printConfig() {
    fmt.Printf("Configuration loaded successfully:\n")
    fmt.Printf("Server Port: %s\n", viper.GetString("port"))
    fmt.Printf("Database Host: %s\n", viper.GetString("database.host"))
    fmt.Printf("Database Port: %s\n", viper.GetString("database.port"))
    fmt.Printf("Database Name: %s\n", viper.GetString("database.dbname"))
    fmt.Printf("Database User: %s\n", viper.GetString("database.user"))
    fmt.Printf("Reddis server: %s\n",viper.GetString("redis.host"))
    
}