package main

import "fmt"

func legacyLlamaDistribution() (llamaAsset, error) {
	switch platformKey() {
	case "darwin-amd64":
		return llamaAsset{"llama-b13170-bin-macos-x64.tar.gz", "4cf88a6ee9c217901d6e7c574f6299acb85839a81bb8ea35678387f8bae35ddb", 12864531}, nil
	case "windows-amd64":
		return llamaAsset{"llama-b13636-bin-win-cpu-x64.zip", "f122215cc06a086f33354a53eac7333744278b7aa9c1c77191c4447d29483af4", 27765259}, nil
	case "linux-amd64":
		return llamaAsset{"llama-b13636-bin-ubuntu-x64.tar.gz", "7937daae920a2a00ad0d313b2e4c1d8f9679453b7a89c507f7c93990293ac9a0", 24813288}, nil
	case "linux-arm64":
		return llamaAsset{"llama-b13636-bin-ubuntu-arm64.tar.gz", "7c914ecdb6b2a30f4dc9659911f83327db3711319d96892af699e6b804c47f1c", 20244738}, nil
	case "darwin-arm64":
		return llamaAsset{"llama-b13636-bin-macos-arm64.tar.gz", "a594ef242938f86ce41a4bab8c958d1a3256e3db94d207e63050c40370c064b4", 17904741}, nil
	}
	return llamaAsset{}, fmt.Errorf("Integrated llama.cpp runtime unavailable for %s", platformKey())
}

func legacyLlamaDistributionMode(mode string) (llamaAsset, error) {
	if mode == "cpu" || mode == "metal" && platformKey() == "darwin-arm64" {
		return legacyLlamaDistribution()
	}
	if mode == "vulkan" {
		switch platformKey() {
		case "windows-amd64":
			return llamaAsset{"llama-b13636-bin-win-vulkan-x64.zip", "53b2798a10f5a336992037d8801986596dfb0050c068c7cfff16e9ee789596eb", 31155240}, nil
		case "linux-amd64":
			return llamaAsset{"llama-b13636-bin-ubuntu-vulkan-x64.tar.gz", "3bf050c0099229be0faef2627cf56e345a7c101e05122d2d0cc6abb7c1c19b7c", 29495405}, nil
		case "linux-arm64":
			return llamaAsset{"llama-b13636-bin-ubuntu-vulkan-arm64.tar.gz", "600d60ae26529885c207fda6146c8db98d0602ef1191fbedf8343d926e3bcd52", 24923981}, nil
		}
	}
	return llamaAsset{}, fmt.Errorf("Requested acceleration runtime is unavailable for this platform")
}
