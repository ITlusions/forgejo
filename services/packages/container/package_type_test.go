// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package container

import (
	"testing"

	packages_model "forgejo.org/models/packages"
	container_module "forgejo.org/modules/packages/container"

	"github.com/stretchr/testify/assert"
)

func TestPackageTypeFor(t *testing.T) {
	assert.Equal(t, packages_model.TypeHelm, packageTypeFor(&container_module.Metadata{Type: container_module.TypeHelm}))
	assert.Equal(t, packages_model.TypeContainer, packageTypeFor(&container_module.Metadata{Type: container_module.TypeOCI}))
	assert.Equal(t, packages_model.TypeContainer, packageTypeFor(nil))
}
