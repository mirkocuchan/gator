package config

import (
    "os"
    "encoding/json"
    
)


type Config struct {
    DBURL string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(name string) error{
    
    home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
    jsonFileAdd := home + "/.gatorconfig.json"

    c.CurrentUserName = name
    jsonData, err := json.Marshal(c)
    if err != nil {
        return err
    }
    err = os.WriteFile(jsonFileAdd, jsonData, 0644)
    if err != nil {
        return err
    }
    return nil
}

func Read() (Config, error) {
    home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
    jsonFileAdd := home + "/.gatorconfig.json"

    res, err := os.ReadFile(jsonFileAdd)
    if err != nil {
        return Config{}, err
    }
    var config Config

    if err := json.Unmarshal(res, &config); err != nil {
        return Config{}, err
    }
    
    return config, nil
}