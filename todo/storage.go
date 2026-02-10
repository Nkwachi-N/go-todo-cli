package todo

import "encoding/json"
import "os"

func Load(filename string) ([]Todo, error) {
	bytes, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		return []Todo{}, nil
	} else if err != nil {
		return nil, err
	}
	var todos []Todo
	err = json.Unmarshal(bytes, &todos)
	return todos, err
}

func Save(filename string, todos []Todo) error {
	bytes, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, bytes, 0644)
}
