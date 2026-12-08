// Code generated from canonical protocol manifest v2. DO NOT EDIT.

package protocol

// MatchmakingStateOptions holds optional details about what triggered a change in matchmaking state.
type MatchmakingStateOptions struct {
	// TriggeringPlayerName is the name of the player that triggered the change in matchmaking state.
	TriggeringPlayerName Optional[string]
	// TriggeredByLocalPlayer specifies if the change in matchmaking state was triggered by the local player.
	TriggeredByLocalPlayer Optional[bool]
}

// Marshal reads or writes MatchmakingStateOptions using its canonical wire layout.
func (x *MatchmakingStateOptions) Marshal(io IO) {
	OptionalFunc(io, &x.TriggeringPlayerName, func(value *string) {
		io.StringLimits(value, 0, 40)
	})
	OptionalFunc(io, &x.TriggeredByLocalPlayer, io.Bool)
}
