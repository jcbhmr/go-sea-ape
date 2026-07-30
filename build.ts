#!/usr/bin/env -S deno --allow-all
import { $ } from "execa"
import { temporaryDirectory } from "tempy"
import { join } from "@std/path"

const work = temporaryDirectory()
const goversion = "go1.26.5"
await $`curl -fsSLo ${join(work, "go.linux-amd64.tar.gz")} ${`https://go.dev/dl/${goversion}.linux-amd64.tar.gz`}`
await $`curl -fsSLo ${join(work, "go.linux-arm64.tar.gz")} ${`https://go.dev/dl/${goversion}.linux-arm64.tar.gz`}`
await $`tar -xzf ${join(work, "go.linux-amd64.tar.gz")} --exclude=${"go/bin"} --exclude=${"go/pkg/tool"}`
await $`tar -xzf ${join(work, "go.linux-amd64.tar.gz")} --strip-components=1 -C ${join(work, "go.linux-amd64")} --wildcards ${"go/bin/*"} ${"go/pkg/tool/*_*/*"}`
await $`tar -xzf ${join(work, "go.linux-arm64.tar.gz")} --strip-components=1 -C ${join(work, "go.linux-arm64")} --wildcards ${"go/bin/*"} ${"go/pkg/tool/*_*/*"}`
await Deno.rename(join(work, "go.linux"))

const goVersion = "1.26.5"
const goTargets = [
    { os: "linux", arch: "amd64" },
    { os: "linux", arch: "arm64" },
    { os: "windows", arch: "amd64" },
    { os: "windows", arch: "arm64" },
    { os: "darwin", arch: "amd64" },
    { os: "darwin", arch: "arm64" },
    { os: "openbsd", arch: "amd64" },
    { os: "openbsd", arch: "arm64" },
    { os: "freebsd", arch: "amd64" },
    { os: "freebsd", arch: "arm64" },
    { os: "netbsd", arch: "amd64" },
    { os: "netbsd", arch: "arm64" },
]

async function cxx(options: {
    files: string[];
    outputPath?: string;
    define: Record<string, string>;
}): Promise<{
    success: true;
    outputFiles?: string[];
}> {

}
