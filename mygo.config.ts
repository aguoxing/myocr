// The app's configuration, read by `mygo dev` and `mygo build`.
export default ({ command }: { command: string }) => ({
  name: "MyOCR",
  identifier: "dev.aguoxing.myocr",
  slug: "myocr",
  version: "0.2.0",
  out: "build",
  urlSchemes: [command === "dev" ? "myocr-dev" : "myocr"],
  updates: {
    publicKey: "cZQn0dpF5LLJ+BdjhkrDXqkslLCv7J1016GQlMcGfRE=",
    github: "aguoxing/myocr",
    // No delta updates: each build serves one full update archive, so no
    // earlier archive is downloaded to diff against.
    deltas: 0,
  },
  linux: {
    comment: "Offline OCR for images",
    categories: ["Graphics", "Utility"],
    webview: false,
  },
});
