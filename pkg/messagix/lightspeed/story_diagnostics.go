package lightspeed

import (
	"github.com/rs/zerolog"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

// LogStoryContactSyncShapes records only the shape of the provider's story contact operation.
func LogStoryContactSyncShapes(log *zerolog.Logger, source string, databaseID int64, stories []*table.LSStoryContactSyncFromBucket) {
	for _, story := range stories {
		event := log.Info().
			Str("source", source).
			Int("argument_count", len(story.ArgumentTypes)).
			Strs("argument_types", story.ArgumentTypes)
		if databaseID > 0 {
			event.Int64("sync_database", databaseID)
		}
		event.Msg("LightSpeed storyContactSyncFromBucket shape")
	}
}
