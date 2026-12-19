package net.remoon.well_net.modules.androidbg

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder

// WellNetService is the app's long-running foreground service: a
// specialUse service with an ongoing notification that keeps the process
// (and its local PocketBase, Caddy and tunnel) alive in the background.
class WellNetService : Service() {
    companion object {
        const val EXTRA_TITLE = "net.remoon.wellnet.title"
        const val EXTRA_TEXT = "net.remoon.wellnet.text"
        private const val CHANNEL = "net.remoon.wellnet.background"
        private const val ID = 0x776e6574 // "wnet"
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val nm = getSystemService(NotificationManager::class.java)
        if (nm.getNotificationChannel(CHANNEL) == null) {
            nm.createNotificationChannel(NotificationChannel(CHANNEL, "well-net", NotificationManager.IMPORTANCE_LOW))
        }
        val n = Notification.Builder(this, CHANNEL)
            .setSmallIcon(applicationInfo.icon)
            .setContentTitle(intent?.getStringExtra(EXTRA_TITLE) ?: "well-net")
            .setContentText(intent?.getStringExtra(EXTRA_TEXT).orEmpty())
            .setOngoing(true)
            .build()
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                startForeground(ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
            } else {
                startForeground(ID, n)
            }
        } catch (e: Exception) {
            android.util.Log.w("well-net", "androidbg: ${e.message}")
            stopSelf()
        }
        return START_STICKY
    }
}
