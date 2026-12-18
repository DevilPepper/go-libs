package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/DevilPepper/go-libs/auth"
	"github.com/DevilPepper/go-libs/environment"
	"github.com/spf13/cobra"
)

func GetLoginLogout(app string, requireClientSecret bool, additionalScopes ...string) (*cobra.Command, *cobra.Command, func(context.Context) *http.Client) {
	APP := strings.ToUpper(app)
	issuerUrl := fmt.Sprintf("%s_ISSUER_URL", APP)
	clientId := fmt.Sprintf("%s_CLIENT_ID", APP)
	clientSecret := fmt.Sprintf("%s_CLIENT_SECRET", APP)

	required := []string{issuerUrl, clientId}
	if requireClientSecret {
		required = append(required, clientSecret)
	}

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: fmt.Sprintf("Login to %s via OAuth2", app),
		RunE: SilentE(func(cmd *cobra.Command, args []string) error {
			environment.AssertVariables(required...)

			return auth.Login(
				cmd.Context(),
				os.Getenv(issuerUrl),
				os.Getenv(clientId),
				os.Getenv(clientSecret),
				app,
				additionalScopes...,
			)
		}),
	}

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Logout and remove stored tokens",
		RunE: SilentE(func(cmd *cobra.Command, args []string) error {
			environment.AssertVariables(required...)
			return auth.Logout(
				cmd.Context(),
				os.Getenv(issuerUrl),
				os.Getenv(clientId),
				os.Getenv(clientSecret),
				app,
			)
		}),
	}

	getAuthClient := func(ctx context.Context) *http.Client {
		environment.AssertVariables(required...)
		return auth.AuthClient(
			ctx,
			os.Getenv(issuerUrl),
			os.Getenv(clientId),
			os.Getenv(clientSecret),
			app,
		)
	}

	return loginCmd, logoutCmd, getAuthClient
}
