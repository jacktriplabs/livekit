package rtc

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/logger"

	"github.com/livekit/livekit-server/pkg/rtc/types/typesfakes"
)

func TestIsTrackNeeded(t *testing.T) {
	const audio, video = livekit.TrackType_AUDIO, livekit.TrackType_VIDEO
	for _, tc := range []struct {
		name       string
		subscriber livekit.ParticipantIdentity
		publisher  livekit.ParticipantIdentity
		trackName  string
		kind       livekit.TrackType
		want       bool
	}{
		{"bridge gets a user's audio", "livekit-bridge", "alice", "mic", audio, true},
		{"bridge gets no video", "livekit-bridge", "alice", "camera", video, false},
		{"egress gets video", "egress-service-1", "alice", "camera", video, true},
		{"egress gets no audio", "egress-service-1", "livekit-bridge", "egress-service-1", audio, false},
		{"video capturer gets video", "video-capturer", "alice", "camera", video, true},
		{"video capturer gets no audio", "video-capturer", "livekit-bridge", "video-capturer", audio, false},
		{"user gets video", "alice", "bob", "camera", video, true},
		{"user gets own mix from the bridge", "alice", "livekit-bridge", "alice", audio, true},
		{"user gets no other user's mix", "alice", "livekit-bridge", "bob", audio, false},
		{"user gets no direct audio", "alice", "bob", "alice", audio, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isTrackNeeded(tc.subscriber, tc.publisher, tc.trackName, tc.kind))
		})
	}
}

func TestAddSubscriberRejectsTrackNotNeeded(t *testing.T) {
	track := &typesfakes.FakeMediaTrack{}
	track.KindReturns(livekit.TrackType_AUDIO)
	track.PublisherIdentityReturns("bob")
	sub := &typesfakes.FakeLocalParticipant{}
	sub.IDReturns("subID")
	sub.IdentityReturns("alice")
	subs := NewMediaTrackSubscriptions(MediaTrackSubscriptionsParams{MediaTrack: track, Logger: logger.GetLogger()})

	subTrack, err := subs.AddSubscriber(sub, nil)

	require.ErrorIs(t, err, ErrTrackNotNeeded)
	require.Nil(t, subTrack)
}
