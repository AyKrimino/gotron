package config

type GameConfig struct {
	Game GameSettings `yaml:"game"`
}

type GameSettings struct {
	Arena  ArenaConfig   `yaml:"arena"`
	Rules  RulesConfig   `yaml:"rules"`
	Spawns []SpawnConfig `yaml:"spawns"`
}

type ArenaConfig struct {
	Rows int `yaml:"rows"`
	Cols int `yaml:"cols"`
}

type RulesConfig struct {
	MaxPlayers int `yaml:"max_players"`
}

type SpawnConfig struct {
	PlayersCount int             `yaml:"player_count"`
	Description  string          `yaml:"description"`
	Positions    []SpawnPosition `yaml:"positions"`
}

type SpawnPosition struct {
	X         int   `yaml:"x"`
	Y         int   `yaml:"y"`
	Direction uint8 `yaml:"direction"`
}

type ServerConfig struct {
	Server ServerSettings `yaml:"server"`
}

type ServerSettings struct {
	TickRate int    `yaml:"tick_rate"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
}

func (g GameConfig) GetSpawnConfig(playersCount int) *SpawnConfig {
	for _, s := range g.Game.Spawns {
		if s.PlayersCount == playersCount {
			return &s
		}
	}
	return nil
}
