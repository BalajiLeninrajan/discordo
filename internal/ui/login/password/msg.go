package password

import (
	"errors"

	"github.com/ayn2op/arikawa/v3/api"
	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/discordo/internal/http"
	"github.com/ayn2op/discordo/internal/ui/login/captcha"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
)

type TokenMsg string

// inputMsg is the text and cursor that typing in an input left.
type inputMsg struct {
	text   string
	cursor int
}

type (
	loginMsg    inputMsg
	passwordMsg inputMsg
	focusMsg    focus
	hoverMsg    bool
	submitMsg   struct{}
)

func submitLogin(login, password string) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		headers := http.Headers()
		headers.Set("Referer", "https://discord.com/login")

		client := http.NewClient("")
		client.OnRequest = append(client.OnRequest, httputil.WithHeaders(headers))

		return logIn(client, login, password)
	})
}

// logIn sends the credentials. If Discord wants a captcha first, it asks for one and retries with the same client, so the cookies carry over.
func logIn(client *api.Client, login, password string) tview.Msg {
	loginResp, err := client.Login(login, password)
	if challenge, ok := captcha.FromError(err); ok {
		return captcha.Require(challenge, func(key string) tview.Msg {
			client.OnRequest = append(client.OnRequest, httputil.WithHeaders(challenge.Headers(key)))
			return logIn(client, login, password)
		})
	}
	if err != nil {
		return err
	}

	if loginResp.Token != "" {
		return TokenMsg(loginResp.Token)
	}

	if loginResp.MFA {
		return errors.New("multi-factor authentication is required; use token or QR login")
	}

	return errors.New("login response did not include a token")
}
