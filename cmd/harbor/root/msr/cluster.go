// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package msr holds MSR-only commands. They are registered from cmd/harbor/root/cmd.go
// with a single AddCommand call, so upstream rebases touch one line only.
package msr

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-openapi/runtime"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v4"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/msr_license"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/systeminfo"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
)

// Commands returns the MSR-only command groups.
func Commands() []*cobra.Command {
	return []*cobra.Command{clusterCommand()}
}

func clusterCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "MSR cluster identity and licence",
	}
	cmd.AddCommand(clusterInfoCommand())
	return cmd
}

type clusterInfo struct {
	Version   string `json:"version" yaml:"version"`
	ClusterID string `json:"cluster_id" yaml:"cluster_id"`
	License   string `json:"license" yaml:"license"`
}

func clusterInfoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show the MSR version, Cluster ID and licence state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, c, err := utils.ContextWithClient()
			if err != nil {
				return err
			}

			si, err := c.Systeminfo.GetSystemInfo(ctx, &systeminfo.GetSystemInfoParams{})
			if err != nil {
				return fmt.Errorf("get system info: %w", err)
			}
			info := clusterInfo{}
			if v := si.Payload.HarborVersion; v != nil {
				info.Version = *v
			}
			if id := si.Payload.MsrClusterID; id != nil && *id != "" {
				info.ClusterID = *id
			} else {
				return fmt.Errorf("server reports no MSR Cluster ID (MSR 4.13.8 or newer is required)")
			}

			lic, err := c.MsrLicense.GetMsrLicense(ctx, &msr_license.GetMsrLicenseParams{})
			switch {
			case err == nil:
				info.License = licenseSummary(lic.Payload)
			case isStatus(err, 404):
				info.License = "not available on this MSR version"
			default:
				return fmt.Errorf("get licence: %w", err)
			}

			if f := cmd.Flag("output-format"); f != nil {
				switch f.Value.String() {
				case "json":
					out, _ := json.MarshalIndent(info, "", "  ")
					fmt.Println(string(out))
					return nil
				case "yaml":
					out, _ := yaml.Marshal(info)
					fmt.Print(string(out))
					return nil
				}
			}
			fmt.Printf("Version:    %s\nCluster ID: %s\nLicence:    %s\n", info.Version, info.ClusterID, info.License)
			return nil
		},
	}
}

// isStatus reports whether err is an untyped go-openapi API error with the given HTTP code,
// which is what the generated client returns for a status code the spec does not declare.
func isStatus(err error, code int) bool {
	var apiErr *runtime.APIError
	return errors.As(err, &apiErr) && apiErr.IsCode(code)
}

// licenseSummary renders status, tier and expiry; unset fields are skipped.
func licenseSummary(l *models.MsrLicense) string {
	if l == nil || l.Status == nil {
		return "unknown"
	}
	s := *l.Status
	if l.Tier != nil && *l.Tier != "" {
		s += ", tier " + *l.Tier
	}
	if l.ExpiredAt != nil {
		s += ", expires " + l.ExpiredAt.String()
	}
	return s
}
