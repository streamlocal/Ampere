cask "ampere" do
  version "1.1.0"
  sha256 "aadeafddc93ade23d9b931b2a1d9218f5594994832403f4a0efd96f2b2a28c06"

  url "https://github.com/streamlocal/Ampere/releases/download/v#{version}/Ampere-macOS.zip"
  name "Ampere"
  desc "Lightweight cross-platform battery, thermal, and per-process power monitor"
  homepage "https://github.com/streamlocal/Ampere"

  depends_on arch: :arm64
  depends_on macos: ">= :big_sur"

  app "Ampere.app"

  postflight do
    system_command "/usr/bin/xattr",
                   args: ["-cr", "#{appdir}/Ampere.app"],
                   sudo: false
  end

  zap trash: [
    "~/Library/Caches/com.wails.Ampere",
    "~/Library/Preferences/com.wails.Ampere.plist",
    "~/Library/WebKit/com.wails.Ampere",
  ]
end
