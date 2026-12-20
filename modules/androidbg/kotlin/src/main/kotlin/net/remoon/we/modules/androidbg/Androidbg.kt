package net.remoon.we.modules.androidbg

import android.content.Intent
import android.os.Build
import dev.mygo.Native

// The implementation of package androidbg on Android: a foreground service
// (WeService) started from the app's process so Android keeps it
// running once the app leaves the screen.

fun makeKeeper(): Keeper = AndroidKeeper()

private class AndroidKeeper : Keeper {
    override fun start(title: String, text: String) {
        val ctx = Native.context
        val intent = Intent(ctx, WeService::class.java)
            .putExtra(WeService.EXTRA_TITLE, title)
            .putExtra(WeService.EXTRA_TEXT, text)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            ctx.startForegroundService(intent)
        } else {
            ctx.startService(intent)
        }
    }

    override fun stop() {
        Native.context.stopService(Intent(Native.context, WeService::class.java))
    }
}
