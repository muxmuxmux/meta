package connector

import (
	"context"
	"errors"
	"sync"

	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-meta/pkg/messagix/securehistory"
	"go.mau.fi/mautrix-meta/pkg/messagix/securehistory/opaque"
	"go.mau.fi/mautrix-meta/pkg/metaid"
)

var (
	ErrHistoryRestoreRunning      = errors.New("a Messenger history restore attempt is already running")
	ErrHistoryPINFormat           = errors.New("enter your six-digit PIN")
	ErrHistoryEnrollmentPending   = errors.New("Messenger hasn't confirmed history setup")
	ErrHistoryNotMessenger        = errors.New("encrypted history restore is only available for Messenger")
	ErrHistoryNoAttemptsRemaining = errors.New("no PIN attempts remaining")
)

// EncryptedHistoryStatus describes a login's Messenger secure storage backup.
type EncryptedHistoryStatus struct {
	// Enrolled is true once Messenger has confirmed this device as a backup device.
	Enrolled bool `json:"enrolled"`
	// Pending is true when enrollment was sent but Messenger never confirmed it.
	Pending           bool `json:"pending,omitempty"`
	HasBackup         bool `json:"has_backup"`
	AttemptsRemaining *int `json:"attempts_remaining,omitempty"`
}

var restoreLocks sync.Map

func (m *MetaClient) restoreLock() *sync.Mutex {
	lock, _ := restoreLocks.LoadOrStore(m.UserLogin.ID, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// EncryptedHistoryStatus reports the backup and the attempts left without using an attempt. An
// enrolled login makes no request.
func (m *MetaClient) EncryptedHistoryStatus(ctx context.Context) (*EncryptedHistoryStatus, error) {
	if m.LoginMeta == nil || !m.LoginMeta.Platform.IsMessenger() {
		return nil, ErrHistoryNotMessenger
	}
	if device := m.historyDevice(); device != nil {
		return &EncryptedHistoryStatus{Enrolled: device.ID != "", Pending: device.ID == "", HasBackup: true}, nil
	}
	history := m.Client.GetSecureHistoryClient()
	backup, err := history.GetBackup(ctx)
	if errors.Is(err, securehistory.ErrNoPINBackup) {
		return &EncryptedHistoryStatus{}, nil
	} else if err != nil {
		return nil, err
	}
	status, err := history.GetPINStatus(ctx, backup)
	if errors.Is(err, securehistory.ErrNoPINBackup) {
		return &EncryptedHistoryStatus{}, nil
	} else if err != nil {
		return nil, err
	}
	return &EncryptedHistoryStatus{HasBackup: status.Registered, AttemptsRemaining: status.AttemptsRemaining}, nil
}

// RestoreEncryptedHistory makes exactly one PIN attempt and, when it succeeds, enrolls this login
// as a device of the backup. It zeroes pin before returning and never retries. A wrong PIN returns
// a *securehistory.RecoveryError carrying the attempts Messenger reports left. Restoring messages is
// left to the caller (see ReopenEncryptedBackfill).
func (m *MetaClient) RestoreEncryptedHistory(ctx context.Context, pin []byte) error {
	defer clear(pin)
	if m.LoginMeta == nil || !m.LoginMeta.Platform.IsMessenger() {
		return ErrHistoryNotMessenger
	} else if !historyPINPattern.Match(pin) {
		return ErrHistoryPINFormat
	} else if !m.Main.Config.E2EEBackfill {
		return errors.New("encrypted history is disabled in the Messenger connector")
	}
	lock := m.restoreLock()
	if !lock.TryLock() {
		return ErrHistoryRestoreRunning
	}
	defer lock.Unlock()
	if device := m.historyDevice(); device != nil {
		if device.ID == "" {
			return ErrHistoryEnrollmentPending
		}
		return nil
	}
	history := m.Client.GetSecureHistoryClient()
	backup, err := history.GetBackup(ctx)
	if err != nil {
		return err
	}
	status, err := history.GetPINStatus(ctx, backup)
	if err != nil {
		return err
	} else if !status.Registered {
		return securehistory.ErrNoPINBackup
	} else if status.AttemptsRemaining != nil && *status.AttemptsRemaining <= 0 {
		return &securehistory.RecoveryError{Code: ErrHistoryNoAttemptsRemaining.Error(), AttemptsRemaining: status.AttemptsRemaining}
	}
	login := &MessengerHistoryLogin{historyBackup: backup}
	err = login.restoreHistory(ctx, m, pin)
	if errors.Is(err, opaque.ErrInvalidPIN) {
		recoveryErr := &securehistory.RecoveryError{Code: "incorrect PIN"}
		if after, statusErr := history.GetPINStatus(context.WithoutCancel(ctx), backup); statusErr == nil {
			recoveryErr.AttemptsRemaining = after.AttemptsRemaining
		}
		return recoveryErr
	}
	return err
}

// IsEncryptedHistoryPortal reports whether the portal is an end-to-end encrypted Messenger chat.
func IsEncryptedHistoryPortal(portal *bridgev2.Portal) bool {
	meta, ok := portal.Metadata.(*metaid.PortalMetadata)
	return ok && meta.ThreadType.IsWhatsApp()
}

// CanBackfillEncrypted reports whether this login is enrolled and encrypted history is enabled.
func (m *MetaClient) CanBackfillEncrypted() bool {
	return m.canBackfillEncrypted()
}

// ReopenEncryptedBackfill resets the portal's backfill task so the next backward page starts from
// the oldest message the portal has. It does nothing unless the login is enrolled and the portal is
// an encrypted Messenger chat.
func (m *MetaClient) ReopenEncryptedBackfill(ctx context.Context, portal *bridgev2.Portal) (bool, error) {
	if !m.canBackfillEncrypted() || !IsEncryptedHistoryPortal(portal) {
		return false, nil
	}
	return m.resetMessengerBackfill(ctx, portal.PortalKey)
}
