class GitSuggest < Formula
  desc "Automatically generate Git commit messages"
  homepage "https://github.com/telephant/git-suggest"
  url "https://github.com/telephant/git-suggest/archive/v#{version}.tar.gz"
  sha256 "sha256 of the tar.gz"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-o", bin/"git-suggest", "main.go"
  end

  test do
    system "#{bin}/git-suggest", "--version"
  end
end
