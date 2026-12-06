// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import "github.com/spf13/cobra"

func addCandidateFlags(cmd *cobra.Command) {
	cmd.Flags().String("candidate", "", "append this version as the target")
	cmd.Flags().String("candidate-compose-file", "", "Compose file for the candidate version")
	cmd.Flags().StringArray("candidate-env", nil, "candidate environment KEY=VALUE; repeat for more")
}

func candidateFlags(cmd *cobra.Command) candidateOptions {
	version, _ := cmd.Flags().GetString("candidate")
	file, _ := cmd.Flags().GetString("candidate-compose-file")
	env, _ := cmd.Flags().GetStringArray("candidate-env")
	return candidateOptions{version: version, composeFile: file, env: env}
}
