// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package git

import (
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/fetch"
	gitutil "github.com/ARM-software/golang-utils/utils/git"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

type config struct {
	auth gitutil.GitActionConfig
}

// WithBasicAuth supplies HTTPS credentials. Two empty values clear authentication.
func WithBasicAuth(username, password string) fetch.FetchOption {
	return fetch.Option(func(c *config) error {
		*c = config{}
		if reflection.IsNotEmpty(username) || reflection.IsNotEmpty(password) {
			c.auth.Auth.Username = username
			c.auth.Auth.Password = password
		}
		return nil
	})
}

// WithGitHubAuthentication supplies a GitHub access token for HTTPS repositories.
// It uses "x-access-token" as the username and the token as the password.
// See [GitHub's installation access token example].
//
// [GitHub's installation access token example]: https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/authenticating-as-a-github-app-installation#about-authentication-as-a-github-app-installation
func WithGitHubAuthentication(token string) fetch.FetchOption {
	return fetch.Option(func(c *config) error {
		auth, err := c.auth.WithGitHubAuthentication(token)
		if err != nil {
			return err
		}
		c.auth = auth
		return nil
	})
}

// WithSSH supplies key or agent authentication for ssh:// repositories.
func WithSSH(ssh gitutil.SSHAuthConfig) fetch.FetchOption {
	return fetch.Option(func(c *config) error {
		if !ssh.UseAgent && reflection.IsEmpty(ssh.PrivateKeyPath) || ssh.UseInsecureHostKey && reflection.IsNotEmpty(ssh.KnownHostsFile) {
			return commonerrors.New(commonerrors.ErrInvalid, "SSH authentication")
		}
		*c = config{auth: gitutil.GitActionConfig{SSH: ssh}}
		return nil
	})
}
