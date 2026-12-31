package main

type ServAuthorisedKey struct {
	DataDir string `yaml:"dir"`
	Name    string `yaml:"name"`
}

type ServTlsConfig struct {
	CertFile    string `yaml:"cert-file"`
	PrivKeyFile string `yaml:"privkey-file"`
}

type ServDbConfig struct {
	MaxOpenConns    int `yaml:"max-open-conns"`    // Default 4
	MaxIdleConns    int `yaml:"max-idle-conns"`    // Default 4
	ConnMaxLifetime int `yaml:"conn-max-lifetime"` // Default 180s
	IdleMaxTime     int `yaml:"idle-max-time"`     // Default 180s
}

type WenonahRepoConfig struct {
	ObjectFormat         string `yaml:"object-format"`
	ActionsEnabled       bool   `yaml:"actions-enabled"`
	RequireSignedCommits bool   `yaml:"require-signed-commits"`
	Visibility           string `yaml:"visibility"`
}

type WenonahServerConfig struct {
	BindAddr         string `yaml:"address"`
	DefaultObjFormat string `yaml:"default-object-format"`

	AuthorisedKeys []ServAuthorisedKey `yaml:"authorised-keys"`
	TlsConfig      ServTlsConfig       `yaml:"tls"`
	DbConfig       ServDbConfig        `yaml:"db"`
}
