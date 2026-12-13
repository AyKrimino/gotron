package config

func DefaultGameConfig() GameConfig {
	return GameConfig{
		Game: GameSettings{
			Arena: ArenaConfig{
				Rows: 30,
				Cols: 40,
			},
			Rules: RulesConfig{
				MaxPlayers: 4,
			},
			Spawns: []SpawnConfig{
				{
					PlayersCount: 2,
					Description:  "Standard 1v1 setup",
					Positions: []SpawnPosition{
						{X: 5, Y: 15, Direction: 1},
						{X: 34, Y: 15, Direction: 3},
					},
				},
			},
		},
	}
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Server: ServerSettings{
			TickRate: 10,
			Host:     "127.0.0.1",
			Port:     8080,
		},
	}
}
