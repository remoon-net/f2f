package net.remoon.we.modules.androidbg

import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.PowerManager
import android.provider.Settings
import dev.mygo.Native

// The implementation of package androidbg on Android: a foreground service
// (WeService) started from the app's process so Android keeps it
// running once the app leaves the screen, and the system screens that let
// the user exempt the app from background restrictions (MIUI/HyperOS
// freezes background processes regardless of the foreground service).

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

    override fun ignoringBatteryOptimizations(): Boolean {
        val ctx = Native.context
        val pm = ctx.getSystemService(PowerManager::class.java)
        return pm.isIgnoringBatteryOptimizations(ctx.packageName)
    }

    override fun openBatterySettings(): Boolean {
        val ctx = Native.context
        return startFirst(
            ctx,
            listOf(
                Intent(
                    Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS,
                    Uri.parse("package:" + ctx.packageName),
                ),
                Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS),
                Intent(
                    Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                    Uri.parse("package:" + ctx.packageName),
                ),
            ),
        )
    }

    override fun openAutoStartSettings(): Boolean {
        return startFirst(
            Native.context,
            listOf(
                Intent().setComponent(
                    ComponentName(
                        "com.miui.securitycenter",
                        "com.miui.permcenter.autostart.AutoStartManagementActivity",
                    ),
                ),
            ),
        )
    }

    private fun startFirst(ctx: Context, intents: List<Intent>): Boolean {
        for (intent in intents) {
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            try {
                ctx.startActivity(intent)
                return true
            } catch (_: Exception) {
            }
        }
        return false
    }
}
