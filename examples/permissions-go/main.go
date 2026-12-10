package main

import (
	formal "github.com/formalco/pulumi-formal/sdk/go/formal"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// The same permission as examples/permissions-ts, written against the Go SDK.
const readOnlyLogsCode = `package formal.app

import future.keywords.if
import future.keywords.in

default_app_set := {"Logs"}

# Allow full access to Security Team
allow if {
    "Security Team" in input.user.groups
}
`

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		_, err := formal.NewPermission(ctx, "read_only", &formal.PermissionArgs{
			Name:        pulumi.String("logs read-only"),
			Description: pulumi.String("read only permission for logs"),
			Code:        pulumi.String(readOnlyLogsCode),
			Status:      pulumi.String("draft"),
		})
		return err
	})
}
