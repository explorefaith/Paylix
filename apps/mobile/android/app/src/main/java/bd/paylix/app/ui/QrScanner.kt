package bd.paylix.app.ui

import android.net.Uri
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import androidx.lifecycle.LifecycleOwner
import com.google.mlkit.vision.barcode.BarcodeScanning
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.common.InputImage
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Extracts the 8-digit pairing code from a scanned QR payload.
 * The dashboard QR encodes `swippay://pair?code=12345678`; a bare
 * 8-digit barcode value is accepted too.
 */
fun parsePairingCode(raw: String): String? {
    val value = raw.trim()
    if (value.startsWith("swippay://", ignoreCase = true)) {
        val code = try {
            Uri.parse(value).getQueryParameter("code")
        } catch (_: Exception) {
            null
        }
        return code?.takeIf { Regex("^\\d{8}$").matches(it) }
    }
    return value.takeIf { Regex("^\\d{8}$").matches(it) }
}

/** Full-screen QR scanner for pairing. Calls [onCode] once with a valid code. */
@Composable
fun QrScannerScreen(onBack: () -> Unit, onCode: (String) -> Unit) {
    val context = LocalContext.current
    val handled = remember { AtomicBoolean(false) }
    val mainExecutor = remember { ContextCompat.getMainExecutor(context) }

    val analysisHolder = remember { arrayOfNulls<ImageAnalysis>(1) }
    val lifecycleOwnerHolder = remember { arrayOfNulls<LifecycleOwner>(1) }
    DisposableEffect(Unit) { lifecycleOwnerHolder[0] = context as? LifecycleOwner; onDispose {} }

    Box(Modifier.fillMaxSize().background(Color.Black)) {
        AndroidView(
            modifier = Modifier.fillMaxSize(),
            factory = { ctx ->
                PreviewView(ctx).apply {
                    scaleType = PreviewView.ScaleType.FILL_CENTER
                    bindPreview(this, analysisHolder, lifecycleOwnerHolder, handled, onCode, mainExecutor)
                }
            },
        )

        // Viewfinder frame
        Box(
            Modifier
                .align(Alignment.Center)
                .size(260.dp)
                .clip(RoundedCornerShape(24.dp))
                .border(2.dp, Color.White.copy(alpha = 0.9f), RoundedCornerShape(24.dp)),
        )

        IconButton(
            onClick = onBack,
            modifier = Modifier
                .align(Alignment.TopStart)
                .padding(12.dp)
                .background(Color.Black.copy(alpha = 0.45f), RoundedCornerShape(50)),
        ) {
            Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back", tint = Color.White)
        }

        Box(
            Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .padding(horizontal = 24.dp, vertical = 36.dp)
                .clip(RoundedCornerShape(16.dp))
                .background(Color.Black.copy(alpha = 0.6f))
                .padding(horizontal = 20.dp, vertical = 16.dp),
        ) {
            Text(
                "Point the camera at the QR code on your SwipPay dashboard.",
                style = MaterialTheme.typography.bodyMedium,
                color = Color.White,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }

    DisposableEffect(Unit) {
        val lifecycleOwner = context as? LifecycleOwner
        val cameraExecutor = Executors.newSingleThreadExecutor()
        val scanner = BarcodeScanning.getClient(
            com.google.mlkit.vision.barcode.BarcodeScannerOptions.Builder()
                .setBarcodeFormats(Barcode.FORMAT_QR_CODE)
                .build(),
        )
        val analysis = ImageAnalysis.Builder()
            .setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
            .build()
        analysisHolder[0] = analysis
        analysis.setAnalyzer(cameraExecutor) { proxy ->
            val mediaImage = proxy.image
            if (mediaImage == null) {
                proxy.close()
                return@setAnalyzer
            }
            val input = InputImage.fromMediaImage(mediaImage, proxy.imageInfo.rotationDegrees)
            scanner.process(input)
                .addOnSuccessListener { barcodes ->
                    if (!handled.get()) {
                        for (barcode in barcodes) {
                            val raw = barcode.rawValue ?: continue
                            val code = parsePairingCode(raw)
                            if (code != null && handled.compareAndSet(false, true)) {
                                mainExecutor.execute { onCode(code) }
                                break
                            }
                        }
                    }
                }
                .addOnCompleteListener { proxy.close() }
        }

        onDispose {
            try { ProcessCameraProvider.getInstance(context).get().unbindAll() } catch (_: Exception) {}
            cameraExecutor.shutdown()
            scanner.close()
        }
    }
}

private fun bindPreview(
    previewView: PreviewView,
    analysisHolder: Array<ImageAnalysis?>,
    lifecycleOwnerHolder: Array<LifecycleOwner?>,
    handled: AtomicBoolean,
    onCode: (String) -> Unit,
    executor: java.util.concurrent.Executor,
) {
    val context = previewView.context
    var analysis = analysisHolder[0]
    var owner = lifecycleOwnerHolder[0]
    if (analysis == null || owner == null) {
        // Analyzer is created in DisposableEffect which may run after the
        // AndroidView factory; wait a frame and retry once.
        previewView.post {
            val a2 = analysisHolder[0]
            val o2 = lifecycleOwnerHolder[0]
            if (a2 != null && o2 != null) bindPreviewNow(previewView, a2, o2, executor)
        }
        return
    }
    bindPreviewNow(previewView, analysis!!, owner!!, executor)
}

private fun bindPreviewNow(
    previewView: PreviewView,
    analysis: ImageAnalysis,
    owner: LifecycleOwner,
    executor: java.util.concurrent.Executor,
) {
    val context = previewView.context
    val future = ProcessCameraProvider.getInstance(context)
    future.addListener({
        try {
            val provider = future.get()
            val preview = Preview.Builder().build().also { it.surfaceProvider = previewView.surfaceProvider }
            provider.unbindAll()
            provider.bindToLifecycle(owner, CameraSelector.DEFAULT_BACK_CAMERA, preview, analysis)
        } catch (_: Exception) {
        }
    }, executor)
}
