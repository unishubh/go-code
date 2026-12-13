package config

type AppConfig struct {
	Name     string    `json:"name"`
	Mode     string    `json:"mode"`
	Port     string    `json:"port"`
	DbConfig *DBConfig `json:"db_config,omitempty"`
}

type DBConfig struct {
	Hostname           string `json:"hostname"`
	Password           string `json:"password"`
	Username           string `json:"username"`
	Database           string `json:"database"`
	Port               string `json:"port"`
	MaxOpenConnections int    `json:"max_open_connections"`
	DBDriverName       string `json:"db_driver_name"`
}
