cask "ampere" do
  version "1.1.0"
  sha256 :no_check # Updated automatically once v1.1.0 CI checksum is published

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
