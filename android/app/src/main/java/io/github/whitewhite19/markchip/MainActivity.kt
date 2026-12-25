package io.github.whitewhite19.markchip

import android.annotation.SuppressLint
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.media.MediaScannerConnection
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.provider.MediaStore
import android.util.Base64
import android.view.ViewGroup
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.core.content.FileProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.webkit.WebViewAssetLoader
import org.json.JSONObject
import java.io.File
import java.io.FileOutputStream
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

class MainActivity : ComponentActivity() {

    private lateinit var webView: WebView
    private var pageReady = false
    private var pendingSharedText: String? = null

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }

        val root = FrameLayout(this).apply {
            setBackgroundColor(Color.parseColor("#EEF2F6"))
            layoutParams = ViewGroup.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT
            )
        }

        ViewCompat.setOnApplyWindowInsetsListener(root) { view, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.ime()
            )
            view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            insets
        }

        val assetLoader = WebViewAssetLoader.Builder()
            .addPathHandler("/assets/", WebViewAssetLoader.AssetsPathHandler(this))
            .build()

        webView = WebView(this).apply {
            layoutParams = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT
            )
            setBackgroundColor(Color.parseColor("#EEF2F6"))
            settings.apply {
                javaScriptEnabled = true
                domStorageEnabled = true
                databaseEnabled = true
                allowFileAccess = false
                allowContentAccess = false
                cacheMode = WebSettings.LOAD_DEFAULT
                builtInZoomControls = false
                displayZoomControls = false
                useWideViewPort = true
                loadWithOverviewMode = true
                textZoom = 100
            }
            addJavascriptInterface(MarkChipBridge(), "MarkChipAndroid")
            webViewClient = object : WebViewClient() {
                override fun shouldInterceptRequest(
                    view: WebView,
                    request: WebResourceRequest
                ): WebResourceResponse? {
                    return assetLoader.shouldInterceptRequest(request.url)
                }

                override fun shouldOverrideUrlLoading(
                    view: WebView,
                    request: WebResourceRequest
                ): Boolean {
                    val uri = request.url ?: return false
                    if (uri.host == "appassets.androidplatform.net") {
                        return false
                    }
                    if (uri.scheme == "http" || uri.scheme == "https") {
                        runCatching {
                            startActivity(Intent(Intent.ACTION_VIEW, uri))
                        }
                        return true
                    }
                    return true
                }

                override fun onPageFinished(view: WebView, url: String) {
                    super.onPageFinished(view, url)
                    pageReady = true
                    flushPendingSharedText()
                }
            }
        }

        root.addView(webView)
        setContentView(root)

        captureSharedIntent(intent)
        webView.loadUrl("https://appassets.androidplatform.net/assets/index.html")

        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                if (!pageReady) {
                    finish()
                    return
                }
                webView.evaluateJavascript(
                    "(function(){ return window.markchipHandleBack ? !!window.markchipHandleBack() : false; })()"
                ) { result ->
                    if (result != "true") {
                        isEnabled = false
                        onBackPressedDispatcher.onBackPressed()
                        isEnabled = true
                    }
                }
            }
        })
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        captureSharedIntent(intent)
        flushPendingSharedText()
    }

    private fun captureSharedIntent(intent: Intent?) {
        if (intent?.action == Intent.ACTION_SEND && intent.type?.startsWith("text/") == true) {
            val shared = intent.getStringExtra(Intent.EXTRA_TEXT)
            if (!shared.isNullOrBlank()) {
                pendingSharedText = shared
            }
        }
    }

    private fun flushPendingSharedText() {
        val text = pendingSharedText ?: return
        if (!pageReady) return
        pendingSharedText = null
        val quoted = JSONObject.quote(text)
        webView.evaluateJavascript(
            "window.markchipImportText && window.markchipImportText($quoted);",
            null
        )
    }

    override fun onDestroy() {
        if (::webView.isInitialized) {
            webView.destroy()
        }
        super.onDestroy()
    }

    inner class MarkChipBridge {

        @JavascriptInterface
        fun readClipboard(): String {
            var clipText = ""
            val latch = CountDownLatch(1)
            runOnUiThread {
                try {
                    val cm = getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
                    val clip = cm?.primaryClip
                    if (clip != null && clip.itemCount > 0) {
                        clipText = clip.getItemAt(0).coerceToText(this@MainActivity)?.toString() ?: ""
                    }
                } catch (_: Throwable) {
                } finally {
                    latch.countDown()
                }
            }
            latch.await(1500, TimeUnit.MILLISECONDS)
            return clipText
        }

        @JavascriptInterface
        fun saveImage(filename: String, mimeType: String, base64Data: String): String {
            return try {
                val safeName = sanitizeFilename(filename, mimeType)
                val safeMime = normalizeMime(mimeType, safeName)
                val bytes = Base64.decode(base64Data, Base64.DEFAULT)

                val savedPath = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                    val resolver = contentResolver
                    val values = ContentValues().apply {
                        put(MediaStore.Images.Media.DISPLAY_NAME, safeName)
                        put(MediaStore.Images.Media.MIME_TYPE, safeMime)
                        put(
                            MediaStore.Images.Media.RELATIVE_PATH,
                            "${Environment.DIRECTORY_PICTURES}/MarkChip"
                        )
                        put(MediaStore.Images.Media.IS_PENDING, 1)
                    }
                    val uri = resolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, values)
                        ?: throw IllegalStateException("无法创建相册条目")
                    resolver.openOutputStream(uri)?.use { it.write(bytes) }
                        ?: throw IllegalStateException("无法写入相册文件")
                    values.clear()
                    values.put(MediaStore.Images.Media.IS_PENDING, 0)
                    resolver.update(uri, values, null, null)
                    "Pictures/MarkChip/$safeName"
                } else {
                    val baseDir = getExternalFilesDir(Environment.DIRECTORY_PICTURES) ?: filesDir
                    val dir = File(baseDir, "MarkChip").apply { mkdirs() }
                    val outFile = uniqueFile(dir, safeName)
                    FileOutputStream(outFile).use { it.write(bytes) }
                    MediaScannerConnection.scanFile(
                        this@MainActivity,
                        arrayOf(outFile.absolutePath),
                        arrayOf(safeMime),
                        null
                    )
                    outFile.absolutePath
                }

                JSONObject().apply {
                    put("ok", true)
                    put("path", savedPath)
                }.toString()
            } catch (t: Throwable) {
                JSONObject().apply {
                    put("ok", false)
                    put("error", t.message ?: "保存失败")
                }.toString()
            }
        }

        @JavascriptInterface
        fun shareImage(filename: String, mimeType: String, base64Data: String): String {
            return try {
                val safeName = sanitizeFilename(filename, mimeType)
                val safeMime = normalizeMime(mimeType, safeName)
                val bytes = Base64.decode(base64Data, Base64.DEFAULT)

                val shareDir = File(cacheDir, "shared").apply { mkdirs() }
                // Clean old cached share files to avoid growing cache over time
                shareDir.listFiles()
                    ?.sortedByDescending { it.lastModified() }
                    ?.drop(8)
                    ?.forEach { it.delete() }

                val outFile = File(shareDir, safeName)
                FileOutputStream(outFile).use { it.write(bytes) }

                val uri: Uri = FileProvider.getUriForFile(
                    this@MainActivity,
                    "${BuildConfig.APPLICATION_ID}.fileprovider",
                    outFile
                )

                runOnUiThread {
                    val sendIntent = Intent(Intent.ACTION_SEND).apply {
                        type = safeMime
                        putExtra(Intent.EXTRA_STREAM, uri)
                        clipData = ClipData.newRawUri(safeName, uri)
                        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                    }
                    startActivity(Intent.createChooser(sendIntent, "分享 MarkChip 长图"))
                }

                JSONObject().apply { put("ok", true) }.toString()
            } catch (t: Throwable) {
                JSONObject().apply {
                    put("ok", false)
                    put("error", t.message ?: "分享失败")
                }.toString()
            }
        }
    }

    private fun sanitizeFilename(raw: String, mime: String): String {
        val cleaned = raw.trim()
            .replace(Regex("[\\\\/:*?\"<>|\\r\\n]+"), "_")
            .trim('.', ' ', '_')
            .take(64)
            .ifEmpty { "MarkChip_${System.currentTimeMillis()}" }
        val lower = cleaned.lowercase()
        return if (lower.endsWith(".png") || lower.endsWith(".jpg") ||
            lower.endsWith(".jpeg") || lower.endsWith(".webp")
        ) {
            cleaned
        } else {
            val ext = when {
                mime.contains("webp", true) -> ".webp"
                mime.contains("jpeg", true) || mime.contains("jpg", true) -> ".jpg"
                else -> ".png"
            }
            cleaned + ext
        }
    }

    private fun normalizeMime(mime: String, filename: String): String {
        val lower = filename.lowercase()
        return when {
            mime.startsWith("image/") -> mime
            lower.endsWith(".webp") -> "image/webp"
            lower.endsWith(".jpg") || lower.endsWith(".jpeg") -> "image/jpeg"
            else -> "image/png"
        }
    }

    private fun uniqueFile(dir: File, name: String): File {
        var f = File(dir, name)
        if (!f.exists()) return f
        val dot = name.lastIndexOf('.')
        val stem = if (dot > 0) name.substring(0, dot) else name
        val ext = if (dot > 0) name.substring(dot) else ""
        for (i in 1..999) {
            f = File(dir, "${stem}_$i$ext")
            if (!f.exists()) return f
        }
        return File(dir, "${stem}_${System.currentTimeMillis()}$ext")
    }
}
