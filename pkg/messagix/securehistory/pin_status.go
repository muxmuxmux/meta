package securehistory

import "context"

// PINStatus is what Vesta reports about a backup's PIN before any attempt.
type PINStatus struct {
	Registered        bool
	AttemptsRemaining *int
}

// GetPINStatus runs only the Vesta login init query. It sends no PIN material and does not use an
// attempt.
func (c *Client) GetPINStatus(ctx context.Context, backup *Backup) (*PINStatus, error) {
	if backup == nil || backup.vestaID() == "" {
		return nil, ErrNoPINBackup
	}
	init, err := request[vestaInit](ctx, c.HTTP,
		"VestaServerGraphQLLoginProviderInitQuery", "fbid_based_auth_layer_vesta_login_init",
		map[string]any{"request": map[string]any{
			"fbid":                     backup.vestaID(),
			"product_use_case":         "MSGR_ENC_BACKUP",
			"vesta_client_api_version": 6,
		}})
	if err != nil {
		return nil, err
	} else if init == nil {
		return &PINStatus{}, nil
	}
	return &PINStatus{Registered: init.Registered, AttemptsRemaining: init.AttemptsRemaining}, nil
}
