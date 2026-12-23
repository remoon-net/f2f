// @ts-nocheck
const release = !!process.env.MYGO_ANDROID_KEYSTORE_PASSWORD;

export default {
  name: "we local",
  slug: "we-local",
  identifier: "net.remoon.we",
  version: "0.3.1",
  copyright: "© 2026 ReMoon.net",
  publisher: "ReMoon.net",
  out: "dist",
  linux: {
    maintainer: "shynome <shynome@gmail.com>",
    comment: "we local 桌面端",
    formats: ["deb"],
    webview: false,
    command: "we-local",
  },
  android: {
    minSdk: 26,
    cleartextLocalhost: true,
    // 没给签名密码时出 debug 签名包，包名带 .debug 避免与正式包冲突。
    ...(release
      ? { keystore: `${process.env.HOME}/well-net.jks`, keyAlias: "well-net" }
      : { identifier: "net.remoon.we.debug" }),
  },
};
