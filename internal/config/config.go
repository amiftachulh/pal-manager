package config

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/alexedwards/argon2id"
)

type Server struct {
	Path                    string `toml:"path"`
	EnableAutoShutdown      bool   `toml:"enable_auto_shutdown"`
	AutoShutdownIdleMinutes int    `toml:"auto_shutdown_idle_minutes"`
}

type Web struct {
	Port         int    `toml:"port"`
	PasswordHash string `toml:"password_hash"`
	JWTSecret    string `toml:"jwt_secret"`
}

type Config struct {
	Server Server `toml:"server"`
	Web    Web    `toml:"web"`
}

var (
	ErrNotFound = errors.New("config file not found")
	ErrInvalid  = errors.New("invalid config file")
)

func Load() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	var cfg Config
	_, err = toml.DecodeFile(configPath, &cfg)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, ErrInvalid
	}

	return &cfg, nil
}

func Initialize() error {
	reader := bufio.NewReader(os.Stdin)
	var cfg Config

	fmt.Println("\n=== PalWorld Server Configuration ===")
	serverPath := promptString(
		reader,
		"Please provide absolute path to your PalWorld Server installation directory.\nExample: /home/user/PalServer",
		"",
		validateRequired,
	)

	settingsPath := filepath.Join(serverPath, "Pal", "Saved", "Config", "LinuxServer", "PalWorldSettings.ini")
	info, err := os.Stat(settingsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("PalWorldSettings.ini not found in the specified directory")
		}
		return fmt.Errorf("failed to access PalWorldSettings.ini: %w", err)
	}
	if info.IsDir() {
		return errors.New("PalWorldSettings.ini is a directory, expected a file")
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to read PalWorldSettings.ini: %w", err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		fmt.Println("Read this documentation to learn how to configure your server:")
		fmt.Println("https://docs.palworldgame.com/settings-and-operation/configuration#location-of-configuration-file")
		fmt.Println("Please make sure you configure AdminPassword and RESTAPIEnabled=True to use this server manager.")
		return errors.New("PalWorldSettings.ini is empty")
	}

	cfg.Server.Path = serverPath

	fmt.Println("=== Auto Shutdown Configuration ===")
	fmt.Printf("Auto shutdown will stop the server when it is idle for a certain amount of time.\n\n")
	cfg.Server.EnableAutoShutdown = promptBool(
		reader,
		"Do you want to enable auto shutdown when the server is idle?",
		false,
	)
	if cfg.Server.EnableAutoShutdown {
		cfg.Server.AutoShutdownIdleMinutes = promptInt(
			reader,
			"How many minutes of idle time before auto shutdown?",
			"10",
			validatePositive,
		)
	}

	fmt.Println("=== Web Configuration ===")
	fmt.Printf("The web interface allows you to manage your PalWorld Server.\n\n")
	cfg.Web.Port = promptInt(
		reader,
		"What port should the web interface run on?",
		"3000",
		validatePort,
	)

	var password, confirmPassword string
	for {
		password = promptPassword("What password do you want to use for the web interface?")
		confirmPassword = promptPassword("Re-type the password for the web interface.")
		if password == confirmPassword {
			break
		}
		fmt.Println(red("Passwords do not match. Please try again."))
	}

	passwordHash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return err
	}

	jwtSecret, err := generateRandomString(32)
	if err != nil {
		return err
	}

	cfg.Web.PasswordHash = passwordHash
	cfg.Web.JWTSecret = jwtSecret

	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(configPath), 0755)
	if err != nil {
		return errors.New("failed to create config directory")
	}

	file, err := os.Create(configPath)
	if err != nil {
		fmt.Println("Failed to create config file:", err)
		return err
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	encoder.Indent = ""
	err = encoder.Encode(cfg)
	if err != nil {
		fmt.Println("Failed to write config file:", err)
		return err
	}

	fmt.Println("Config created! You can now run 'pal-manager start'.")

	return nil
}

func getConfigPath() (string, error) {
	path := os.Getenv("PAL_MANAGER_CONFIG_PATH")
	if path != "" {
		return path, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "pal-manager", "config.toml"), nil
}

func GetStateDir() string {
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		home, _ := os.UserHomeDir()
		stateDir = filepath.Join(home, ".local", "state")
	}
	appStateDir := filepath.Join(stateDir, "pal-manager")
	return appStateDir
}

func generateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
