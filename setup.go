package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

type DatabaseConfig struct {
	Type         string
	Name         string
	User         string
	Password     string
	RootPassword string
	IncludeRedis bool
	RunDocker    bool
}

type Action int

const (
	ActionSetup Action = iota
	ActionDelete
	ActionDeleteDB
	ActionDeleteAllData
)

func main() {
	action := promptAction()

	switch action {
	case ActionSetup:
		handleSetup()
	case ActionDelete:
		handleDeleteService()
	case ActionDeleteDB:
		handleDeleteDatabase()
	case ActionDeleteAllData:
		handleDeleteAllData()
	}
}

func promptAction() Action {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🐳 Docker Compose Database Management Tool")
	fmt.Println("==========================================")
	fmt.Println()
	fmt.Println("What would you like to do?")
	fmt.Println("1. 🚀 Setup new database service")
	fmt.Println("2. 🗑️  Delete service from compose.yaml")
	fmt.Println("3. 🔥 Delete database from service (keep service running)")
	fmt.Println("4. ⚠️  Delete ALL data and remove service")
	fmt.Println()

	for {
		fmt.Print("Enter choice (1-4): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			return ActionSetup
		case "2":
			return ActionDelete
		case "3":
			return ActionDeleteDB
		case "4":
			return ActionDeleteAllData
		default:
			fmt.Println("❌ Invalid choice. Please choose 1-4")
		}
	}
}

func handleSetup() {
	config := promptDatabaseConfig()

	if err := createEnvFile(config); err != nil {
		fmt.Printf("❌ Error creating .env file: %v\n", err)
		return
	}

	if err := updateComposeFile(config); err != nil {
		fmt.Printf("❌ Error updating compose.yaml: %v\n", err)
		return
	}

	fmt.Printf("\n✅ Successfully created %s.env and updated compose.yaml\n", config.Type)

	if config.IncludeRedis {
		fmt.Println("✅ Redis service included")
	}

	if config.RunDocker {
		fmt.Println()
		fmt.Println("🚀 Running docker compose up -d...")
		runDockerCompose(config)
	} else {
		fmt.Println()
		fmt.Println("💡 You can start your services later by running: docker compose up -d")
	}
}

func handleDeleteService() {
	dbType := promptDatabaseType("Which service would you like to remove?")

	if confirmAction(fmt.Sprintf("remove the %s service", dbType)) {
		if err := removeServiceFromCompose(dbType); err != nil {
			fmt.Printf("❌ Error removing service: %v\n", err)
			return
		}

		// Remove env file
		envFile := fmt.Sprintf("%s.env", dbType)
		if _, err := os.Stat(envFile); err == nil {
			os.Remove(envFile)
			fmt.Printf("✅ Removed %s\n", envFile)
		}

		fmt.Printf("✅ Successfully removed %s service from compose.yaml\n", dbType)
		fmt.Println("💡 Run 'docker compose up -d' to apply changes")
	}
}

func handleDeleteDatabase() {
	dbType := promptDatabaseType("Which database would you like to delete data from?")
	dbName := promptDatabaseName()

	if confirmAction(fmt.Sprintf("delete database '%s' from %s", dbName, dbType)) {
		if err := deleteDatabaseData(dbType, dbName); err != nil {
			fmt.Printf("❌ Error deleting database: %v\n", err)
			return
		}
		fmt.Printf("✅ Database '%s' deleted from %s\n", dbName, dbType)
	}
}

func handleDeleteAllData() {
	dbType := promptDatabaseType("Which service would you like to completely remove?")

	fmt.Printf("\n⚠️  WARNING: This will:\n")
	fmt.Printf("   - Stop the %s container\n", dbType)
	fmt.Printf("   - Remove the %s service from compose.yaml\n", dbType)
	fmt.Printf("   - Delete the %s volume and ALL data\n", dbType)
	fmt.Printf("   - Remove the %s.env file\n", dbType)
	fmt.Println("\n🚨 This action is IRREVERSIBLE!")

	if confirmAction("proceed with complete removal") {
		if err := completeServiceRemoval(dbType); err != nil {
			fmt.Printf("❌ Error during complete removal: %v\n", err)
			return
		}
		fmt.Printf("✅ Completely removed %s service and all data\n", dbType)
	}
}

func promptDatabaseConfig() DatabaseConfig {
	reader := bufio.NewReader(os.Stdin)
	var config DatabaseConfig

	fmt.Println("\n🚀 Database Setup")
	fmt.Println("=================")

	config.Type = promptDatabaseType("Which database do you want to setup?")

	fmt.Print("📋 Database name: ")
	config.Name, _ = reader.ReadString('\n')
	config.Name = strings.TrimSpace(config.Name)

	switch config.Type {
	case "mysql":
		config.User = promptInput("👤 MySQL username: ")
		config.Password = promptInput("🔑 MySQL password: ")
		config.RootPassword = promptInput("🔐 MySQL root password: ")
	case "postgres":
		config.User = promptInput("👤 PostgreSQL username: ")
		config.Password = promptInput("🔑 PostgreSQL password: ")
	case "mongodb":
		config.User = promptInput("👤 MongoDB username: ")
		config.Password = promptInput("🔑 MongoDB password: ")
	}

	config.IncludeRedis = promptYesNo("🔄 Include Redis?")
	config.RunDocker = promptYesNo("🚀 Start services now?")

	return config
}

func promptDatabaseType(message string) string {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("\n🗄️  %s:\n1. MySQL\n2. PostgreSQL\n3. MongoDB\n\nEnter choice: ", message)

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(strings.ToLower(choice))

		switch choice {
		case "1", "mysql":
			return "mysql"
		case "2", "postgres", "postgresql":
			return "postgres"
		case "3", "mongodb", "mongo":
			return "mongodb"
		default:
			fmt.Println("❌ Invalid choice. Please choose 1-3")
		}
	}
}

func promptInput(message string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(message)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func promptDatabaseName() string {
	return promptInput("📋 Database name to delete: ")
}

func promptYesNo(message string) bool {
	choice := promptInput(fmt.Sprintf("%s (y/n): ", message))
	return strings.ToLower(choice) == "y" || strings.ToLower(choice) == "yes"
}

func confirmAction(action string) bool {
	fmt.Printf("\n❓ Are you sure you want to %s? (y/n): ", action)
	reader := bufio.NewReader(os.Stdin)
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(strings.ToLower(choice))
	return choice == "y" || choice == "yes"
}

func createEnvFile(config DatabaseConfig) error {
	filename := fmt.Sprintf("%s.env", config.Type)
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var content string
	switch config.Type {
	case "mysql":
		content = fmt.Sprintf(`MYSQL_USER=%s
MYSQL_PASSWORD=%s
MYSQL_ROOT_PASSWORD=%s
MYSQL_DATABASE=%s
`, config.User, config.Password, config.RootPassword, config.Name)
	case "postgres":
		content = fmt.Sprintf(`POSTGRES_USER=%s
POSTGRES_PASSWORD=%s
POSTGRES_DB=%s
`, config.User, config.Password, config.Name)
	case "mongodb":
		content = fmt.Sprintf(`MONGO_INITDB_ROOT_USERNAME=%s
MONGO_INITDB_ROOT_PASSWORD=%s
MONGO_INITDB_DATABASE=%s
`, config.User, config.Password, config.Name)
	}

	_, err = file.WriteString(content)
	return err
}

func updateComposeFile(config DatabaseConfig) error {
	var composeContent string
	var hasExistingFile bool

	if data, err := os.ReadFile("compose.yaml"); err == nil {
		composeContent = string(data)
		hasExistingFile = true
	}

	dbService := getDatabaseServiceTemplate(config)
	volumeName := fmt.Sprintf("%s_data", config.Type)

	var redisService, redisVolume string
	if config.IncludeRedis {
		redisService = getRedisServiceTemplate()
		redisVolume = "redis_data"
	}

	if !hasExistingFile {
		composeContent = createNewComposeContent(dbService, redisService, volumeName, redisVolume, config.IncludeRedis)
	} else {
		composeContent = updateExistingComposeContent(composeContent, dbService, redisService, volumeName, redisVolume, config)
	}

	return os.WriteFile("compose.yaml", []byte(composeContent), 0644)
}

func createNewComposeContent(dbService, redisService, volumeName, redisVolume string, includeRedis bool) string {
	if includeRedis {
		return fmt.Sprintf(`services:
%s

%s

volumes:
  %s:
  %s:
`, dbService, redisService, volumeName, redisVolume)
	}
	return fmt.Sprintf(`services:
%s

volumes:
  %s:
`, dbService, volumeName)
}

func updateExistingComposeContent(content, dbService, redisService, volumeName, redisVolume string, config DatabaseConfig) string {
	if !strings.Contains(content, "services:") {
		if config.IncludeRedis {
			content = fmt.Sprintf("services:\n%s\n\n%s\n\n%s", dbService, redisService, content)
		} else {
			content = fmt.Sprintf("services:\n%s\n%s", dbService, content)
		}
	} else {
		content = addServiceToExisting(content, dbService, config.Type)
		if config.IncludeRedis {
			content = addServiceToExisting(content, redisService, "redis")
		}
	}

	content = addVolumeToExisting(content, volumeName)
	if config.IncludeRedis {
		content = addVolumeToExisting(content, redisVolume)
	}

	return content
}

func getDatabaseServiceTemplate(config DatabaseConfig) string {
	templates := map[string]string{
		"mysql": `  mysql:
    image: mysql:latest
    container_name: mysql
    restart: unless-stopped
    ports:
      - "3306:3306"
    env_file:
      - ./mysql.env
    volumes:
      - mysql_data:/var/lib/mysql`,
		"postgres": `  postgres:
    image: postgres:latest
    container_name: postgres
    restart: unless-stopped
    ports:
      - "5432:5432"
    env_file:
      - ./postgres.env
    volumes:
      - postgres_data:/var/lib/postgresql/data`,
		"mongodb": `  mongodb:
    image: mongo:latest
    container_name: mongodb
    restart: unless-stopped
    ports:
      - "27017:27017"
    env_file:
      - ./mongodb.env
    volumes:
      - mongodb_data:/data/db`,
	}
	return templates[config.Type]
}

func getRedisServiceTemplate() string {
	return `  redis:
    image: redis:latest
    container_name: redis
    restart: unless-stopped
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data`
}

func removeServiceFromCompose(serviceName string) error {
	data, err := os.ReadFile("compose.yaml")
	if err != nil {
		return fmt.Errorf("compose.yaml not found")
	}

	content := string(data)
	lines := strings.Split(content, "\n")
	var result []string
	skipUntilNextService := false

	for _, line := range lines {
		if strings.HasPrefix(line, fmt.Sprintf("  %s:", serviceName)) {
			skipUntilNextService = true
			continue
		}

		if skipUntilNextService {
			if strings.HasPrefix(line, "  ") && strings.Contains(line, ":") && !strings.HasPrefix(line, "    ") {
				// Next service found
				skipUntilNextService = false
				result = append(result, line)
			} else if !strings.HasPrefix(line, " ") && strings.TrimSpace(line) != "" {
				// Reached a new section
				skipUntilNextService = false
				result = append(result, line)
			}
			// Skip this line if we're still in the service definition
		} else {
			result = append(result, line)
		}
	}

	// Remove volume
	volumeName := fmt.Sprintf("%s_data", serviceName)
	result = removeVolumeFromLines(result, volumeName)

	return os.WriteFile("compose.yaml", []byte(strings.Join(result, "\n")), 0644)
}

func removeVolumeFromLines(lines []string, volumeName string) []string {
	var result []string
	for _, line := range lines {
		if strings.TrimSpace(line) == fmt.Sprintf("%s:", volumeName) {
			continue
		}
		result = append(result, line)
	}
	return result
}

func deleteDatabaseData(dbType, dbName string) error {
	if !checkDockerAvailable() {
		return fmt.Errorf("docker not available")
	}

	containerName := dbType
	if dbType == "mongodb" {
		containerName = "mongodb"
	}

	var cmd *exec.Cmd
	switch dbType {
	case "mysql":
		cmd = exec.Command("docker", "exec", containerName, "mysql", "-uroot", "-p", "-e", fmt.Sprintf("DROP DATABASE IF EXISTS %s;", dbName))
	case "postgres":
		cmd = exec.Command("docker", "exec", containerName, "dropdb", "-U", "postgres", dbName)
	case "mongodb":
		cmd = exec.Command("docker", "exec", containerName, "mongosh", "--eval", fmt.Sprintf("db.getSiblingDB('%s').dropDatabase()", dbName))
	default:
		return fmt.Errorf("unsupported database type: %s", dbType)
	}

	fmt.Println("🔄 Deleting database...")
	return cmd.Run()
}

func completeServiceRemoval(serviceName string) error {
	// Stop the container
	fmt.Println("🛑 Stopping container...")
	cmd := exec.Command("docker", "compose", "stop", serviceName)
	cmd.Run() // Ignore errors

	// Remove the container
	fmt.Println("🗑️ Removing container...")
	cmd = exec.Command("docker", "compose", "rm", "-f", serviceName)
	cmd.Run()

	// Remove volume
	volumeName := fmt.Sprintf("%s_data", serviceName)
	fmt.Println("🔥 Removing volume...")
	cmd = exec.Command("docker", "volume", "rm", volumeName)
	cmd.Run()

	// Remove from compose file
	if err := removeServiceFromCompose(serviceName); err != nil {
		return err
	}

	// Remove env file
	envFile := fmt.Sprintf("%s.env", serviceName)
	os.Remove(envFile)

	return nil
}

// Keep the existing utility functions (addServiceToExisting, addVolumeToExisting, etc.)
func addServiceToExisting(content, service, dbType string) string {
	servicePattern := regexp.MustCompile(`(?m)^\s*` + dbType + `:`)
	if servicePattern.MatchString(content) {
		fmt.Printf("⚠️  %s service already exists in compose.yaml, skipping...\n", dbType)
		return content
	}

	lines := strings.Split(content, "\n")
	var result []string
	inServices := false
	servicesEnded := false

	for i, line := range lines {
		result = append(result, line)

		if strings.HasPrefix(line, "services:") {
			inServices = true
			continue
		}

		if inServices && !servicesEnded {
			if strings.HasPrefix(line, "volumes:") || strings.HasPrefix(line, "networks:") ||
				(len(strings.TrimSpace(line)) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t")) {
				serviceLines := strings.Split(service, "\n")
				result = append(result[:len(result)-1], serviceLines...)
				result = append(result, "", line)
				servicesEnded = true
				continue
			}
		}

		if inServices && !servicesEnded && i == len(lines)-1 {
			serviceLines := strings.Split(service, "\n")
			result = append(result, serviceLines...)
		}
	}

	return strings.Join(result, "\n")
}

func addVolumeToExisting(content, volumeName string) string {
	if !strings.Contains(content, "volumes:") {
		content = fmt.Sprintf("%s\nvolumes:\n  %s:\n", content, volumeName)
	} else {
		volumePattern := regexp.MustCompile(`(?m)^\s*` + volumeName + `:`)
		if volumePattern.MatchString(content) {
			return content
		}

		lines := strings.Split(content, "\n")
		var result []string
		inVolumes := false

		for i, line := range lines {
			result = append(result, line)

			if strings.HasPrefix(line, "volumes:") {
				inVolumes = true
				continue
			}

			if inVolumes {
				if len(strings.TrimSpace(line)) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
					result = append(result[:len(result)-1], fmt.Sprintf("  %s:", volumeName), line)
					inVolumes = false
					continue
				}

				if i == len(lines)-1 {
					result = append(result, fmt.Sprintf("  %s:", volumeName))
				}
			}
		}

		content = strings.Join(result, "\n")
	}

	return content
}

func runDockerCompose(config DatabaseConfig) {
	fmt.Println("\n🐳 Starting Docker services...")

	if !checkDockerAvailable() {
		return
	}

	if checkServicesRunning() {
		fmt.Println("🔄 Existing services detected, shutting them down first...")
		if !shutdownServices() {
			return
		}
	}

	cmd := exec.Command("docker", "compose", "up", "-d")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("📦 Running: docker compose up -d")

	if err := cmd.Run(); err != nil {
		fmt.Printf("❌ Error running Docker Compose: %v\n", err)
		fmt.Println("💡 Please make sure Docker is running and try manually:")
		fmt.Println("   docker compose up -d")
		return
	}

	fmt.Println("\n🎉 Services started successfully!")
	showServiceInfo(config)
	showUsefulCommands()
}

func checkDockerAvailable() bool {
	cmd := exec.Command("docker", "--version")
	if err := cmd.Run(); err != nil {
		fmt.Println("❌ Docker is not installed or not in PATH")
		return false
	}

	cmd = exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		fmt.Println("❌ Docker daemon is not running")
		return false
	}

	return true
}

func checkServicesRunning() bool {
	if _, err := os.Stat("compose.yaml"); os.IsNotExist(err) {
		return false
	}

	cmd := exec.Command("docker", "compose", "ps", "-q")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(strings.TrimSpace(string(output))) > 0
}

func shutdownServices() bool {
	fmt.Println("🛑 Shutting down existing services...")

	cmd := exec.Command("docker", "compose", "down")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("❌ Error shutting down services: %v\n", err)
		return false
	}

	fmt.Println("✅ Services shut down successfully")
	return true
}

func showServiceInfo(config DatabaseConfig) {
	fmt.Println("📊 Your services are now running:")

	serviceInfo := map[string]map[string]string{
		"mysql":    {"port": "3306", "icon": "🗄️", "name": "MySQL"},
		"postgres": {"port": "5432", "icon": "🗄️", "name": "PostgreSQL"},
		"mongodb":  {"port": "27017", "icon": "🗄️", "name": "MongoDB"},
	}

	if info, exists := serviceInfo[config.Type]; exists {
		fmt.Printf("   %s %s: localhost:%s\n", info["icon"], info["name"], info["port"])
		fmt.Printf("       📋 Database: %s\n", config.Name)
		fmt.Printf("       👤 Username: %s\n", config.User)
		fmt.Printf("       🔑 Password: (check %s.env)\n", config.Type)
	}

	if config.IncludeRedis {
		fmt.Println("   🔄 Redis: localhost:6379")
	}
}

func showUsefulCommands() {
	fmt.Println("\n📝 Useful commands:")
	fmt.Println("   docker compose ps          - View running services")
	fmt.Println("   docker compose logs -f     - View logs")
	fmt.Println("   docker compose down        - Stop services")
	fmt.Println("   docker compose restart     - Restart services")
}
