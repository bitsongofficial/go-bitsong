package v025

import (
	store "cosmossdk.io/store/types"

	"github.com/bitsongofficial/go-bitsong/app/upgrades"
)

const (
	UpgradeName = "v025"
)

var Upgrade = upgrades.Upgrade{
	UpgradeName:          UpgradeName,
	CreateUpgradeHandler: CreateV025UpgradeHandler,
	StoreUpgrades: store.StoreUpgrades{
		Added:   []string{},
		Deleted: []string{},
	},
}
