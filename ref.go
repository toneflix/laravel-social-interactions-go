package socialinteractions

import (
	"fmt"

	"go.laravel.com/model"
)

// ref is the morph name and key of a model taking part in an interaction.
type ref struct {
	Type string
	ID   int64
}

func refOf[M any](m *M) ref {
	key, ok := toInt64(model.Keys([]M{*m})[0])
	if !ok {
		panic(fmt.Sprintf("socialinteractions: %s needs an integer key", model.MorphName[M]()))
	}

	return ref{Type: model.MorphName[M](), ID: key}
}
