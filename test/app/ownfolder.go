package app

import "context"

type ownFolderKey struct{}

// WithOwnFolder returns a context that tells Test the absolute path of the folder where the calling program keeps its records below the
// repository. It does what -own-folder does, and no test can see it.
func WithOwnFolder(ctx context.Context, dir string) context.Context {
	return context.WithValue(ctx, ownFolderKey{}, dir)
}

func ownFolderOf(ctx context.Context) string {
	dir, _ := ctx.Value(ownFolderKey{}).(string)
	return dir
}
