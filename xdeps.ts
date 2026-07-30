import { UntarStream } from "@std/tar"
import { ZipReaderStream } from "@zip.js/zip.js"
import { parseMediaType } from "@std/media-types"
import { dirname, normalize, join } from "@std/path"
import { ensureDir, exists } from "@std/fs"

function parseContentType(contentType: string | null): [string, Record<string, string>] {
    let [mediaType, parameters] = parseMediaType(contentType ?? "")
    mediaType ||= "application/octet-stream"
    parameters ??= {}
    return [mediaType, parameters]
}

async function doTarGz(goversion: string, goos: string, goarch: string) {
    const root = `.cache/deps/${goversion}.${goos}-${goarch}`
    if (await exists(root, { isDirectory: true })) {
        return root;
    }

    const response = await fetch(`https://go.dev/dl/${goversion}.${goos}-${goarch}.tar.gz`)
    if (response.status !== 200) {
        throw new DOMException(`Expected ${200}, got ${response.status}`)
    }
    const [mediaType] = parseContentType(response.headers.get("Content-Type"))
    if (mediaType !== "application/x-gzip") {
        throw new DOMException(`Expected ${"application/x-gzip"}, got ${response.headers.get("Content-Type")}`)
    }
    if (!response.body) {
        throw new DOMException(`Expected [object ReadableStream], got ${response.body}`)
    }

    for await (
        const entry of response.body
            .pipeThrough(new DecompressionStream("gzip"))
            .pipeThrough(new UntarStream())
    ) {
        const path = normalize(entry.path);
        await ensureDir(join(root, dirname(path)));
        await entry.readable?.pipeTo((await Deno.create(join(root, path))).writable);
    }
    return root
}

async function doZip(goversion: string, goos: string, goarch: string) {
    const root = `.cache/deps/${goversion}.${goos}-${goarch}`
    if (await exists(root, { isDirectory: true })) {
        return root;
    }

    const response = await fetch(`https://go.dev/dl/${goversion}.${goos}-${goarch}.zip`)
    if (response.status !== 200) {
        throw new DOMException(`Expected ${200}, got ${response.status}`)
    }
    const [mediaType] = parseContentType(response.headers.get("Content-Type"))
    if (mediaType !== "application/zip") {
        throw new DOMException(`Expected ${"application/zip"}, got ${response.headers.get("Content-Type")}`)
    }
    if (!response.body) {
        throw new DOMException(`Expected [object ReadableStream], got ${response.body}`)
    }

    for await (const entry of response.body.pipeThrough(new ZipReaderStream())) {
        const path = normalize(entry.filename)
        if (entry.directory) {
            await ensureDir(join(root, path))
        } else {
            await ensureDir(join(root, dirname(path)))
            await entry.readable?.pipeTo((await Deno.create(join(root, path))).writable);
        }
    }
    return root
}

const goversion = "go1.26.5"
export const go_windows_amd64 = await doZip(goversion, "windows", "amd64")
export const go_windows_arm64 = await doZip(goversion, "windows", "arm64")
export const go_linux_amd64 = await doTarGz(goversion, "linux", "amd64")
export const go_linux_arm64 = await doTarGz(goversion, "linux", "arm64")
export const go_darwin_amd64 = await doTarGz(goversion, "darwin", "amd64")
export const go_darwin_arm64 = await doTarGz(goversion, "darwin", "arm64")
export const go_freebsd_amd64 = await doTarGz(goversion, "freebsd", "amd64")
export const go_freebsd_arm64 = await doTarGz(goversion, "freebsd", "arm64")
export const go_netbsd_amd64 = await doTarGz(goversion, "netbsd", "amd64")
export const go_netbsd_arm64 = await doTarGz(goversion, "netbsd", "arm64")
export const go_openbsd_amd64 = await doTarGz(goversion, "openbsd", "amd64")
export const go_openbsd_arm64 = await doTarGz(goversion, "openbsd", "arm64")
