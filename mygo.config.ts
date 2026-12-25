// @ts-nocheck
const release = !!process.env.MYGO_ANDROID_KEYSTORE_PASSWORD;
const version = process.env.VERSION || "0.0.0";

export default {
  // 没给签名密码时出 debug 版本：名字带 debug、包名 .debug、用 debug key 签名。
  name: release ? "we local" : "we local debug",
  slug: "we-local",
  identifier: "net.remoon.we",
  version,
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
    permissions: ["REQUEST_IGNORE_BATTERY_OPTIMIZATIONS"],
    ...(release
      ? { keystore: `${process.env.HOME}/well-net.jks`, keyAlias: "well-net" }
      : { identifier: "net.remoon.we.debug" }),
  },
};
