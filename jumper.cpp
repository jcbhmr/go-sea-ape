#include <filesystem>
#include <system_error>
#include <string>
#include <stdexcept>
#include <unistd.h>
#include <cosmo.h>

auto main(int argc, char *argv[]) -> int {
  using namespace std::string_literals;

  auto goos = std::string();
  if (IsLinux()) {
    goos = "linux"s;
  } else if (IsWindows()) {
    goos = "windows"s;
  } else if (IsXnu()) {
    goos = "darwin"s;
  } else if (IsOpenbsd()) {
    goos = "openbsd"s;
  } else if (IsFreebsd()) {
    goos = "freebsd"s;
  } else if (IsNetbsd()) {
    goos = "netbsd"s;
  } else {
    throw std::runtime_error("unknown os"s);
  }

  auto const goarch = std::string(_ARCH_NAME);
  if (!(goarch == "amd64"s || goarch == "arm64"s)) {
    throw std::runtime_error("unknown arch"s);
  }

  auto const executable_c_str = GetProgramExecutableName();
  if (!executable_c_str) {
    throw std::runtime_error("GetProgramExecutableName() returned NULL"s);
  }
  auto const executable = std::filesystem::path(executable_c_str);

  auto err_code = std::error_code();
  auto executable_resolved = std::filesystem::read_symlink(executable, err_code);
  if (executable_resolved == "") {
    executable_resolved = executable;
  }

  auto executable_resolved_filename_without_exe_suffix = executable_resolved.filename().string();
  if (executable_resolved_filename_without_exe_suffix.ends_with(".exe"s)) {
    executable_resolved_filename_without_exe_suffix.erase(executable_resolved_filename_without_exe_suffix.length() - 4);
  }

  auto exe_suffix = ""s;
  if (IsWindows()) {
    exe_suffix = ".exe"s;
  }

  auto const platform_specific_executable = executable.parent_path() / ("__"s + executable_resolved_filename_without_exe_suffix + "."s + goos + "-"s + goarch + exe_suffix);

  auto const err = execv(platform_specific_executable.c_str(), argv);
  throw std::runtime_error("execv() "s + std::string(std::strerror(err)));
}
