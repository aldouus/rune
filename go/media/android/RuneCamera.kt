package dev.rune

import android.annotation.SuppressLint
import android.app.Activity
import android.graphics.ImageFormat
import android.hardware.camera2.*
import android.media.ImageReader
import android.os.Handler
import android.os.HandlerThread
import android.os.SystemClock
import java.io.Closeable
import kotlin.math.abs

internal class RuneCamera(
    private val activity: Activity,
    private val send: (Int, Int, Int, Int, ByteArray) -> Unit,
    private val fail: () -> Unit,
) : Closeable {
    private val worker = HandlerThread("rune-camera").apply { start() }
    private val handler = Handler(worker.looper)
    private var reader: ImageReader? = null
    private var camera: CameraDevice? = null
    private var closed = false
    private var lastFrame = 0L

    @SuppressLint("MissingPermission")
    @Suppress("DEPRECATION")
    fun start() {
        handler.post {
            try {
                val manager = activity.getSystemService(CameraManager::class.java)
                val id = manager.cameraIdList.firstOrNull {
                    manager.getCameraCharacteristics(it)[CameraCharacteristics.LENS_FACING] ==
                        CameraCharacteristics.LENS_FACING_BACK
                } ?: manager.cameraIdList.first()
                val config = manager.getCameraCharacteristics(id)
                val size = config[CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP]!!
                    .getOutputSizes(ImageFormat.YUV_420_888)
                    .filter { it.width <= 1920 && it.height <= 1920 }
                    .minBy { abs(it.width - 1280) + abs(it.height - 720) }
                val orientation = config[CameraCharacteristics.SENSOR_ORIENTATION] ?: 0
                val display = activity.windowManager.defaultDisplay.rotation * 90
                val front = config[CameraCharacteristics.LENS_FACING] == CameraCharacteristics.LENS_FACING_FRONT
                val rotation = (orientation + (if (front) display else -display) + 360) % 360
                reader = ImageReader.newInstance(size.width, size.height, ImageFormat.YUV_420_888, 3).apply {
                    setOnImageAvailableListener({ source -> consume(source, rotation) }, handler)
                }
                manager.openCamera(id, object : CameraDevice.StateCallback() {
                    override fun onOpened(device: CameraDevice) {
                        if (closed) device.close() else configure(device)
                    }
                    override fun onDisconnected(device: CameraDevice) {
                        device.close()
                        if (!closed) fail()
                    }
                    override fun onError(device: CameraDevice, error: Int) = onDisconnected(device)
                }, handler)
            } catch (_: Exception) {
                fail()
            }
        }
    }

    @Suppress("DEPRECATION")
    private fun configure(device: CameraDevice) {
        camera = device
        try {
            val surface = reader!!.surface
            val request = device.createCaptureRequest(CameraDevice.TEMPLATE_PREVIEW).apply {
                addTarget(surface)
                set(CaptureRequest.CONTROL_AF_MODE, CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_PICTURE)
            }.build()
            device.createCaptureSession(listOf(surface), object : CameraCaptureSession.StateCallback() {
                override fun onConfigured(session: CameraCaptureSession) {
                    if (closed) return
                    try {
                        session.setRepeatingRequest(request, null, handler)
                    } catch (_: Exception) {
                        fail()
                    }
                }
                override fun onConfigureFailed(session: CameraCaptureSession) {
                    if (!closed) fail()
                }
            }, handler)
        } catch (_: Exception) {
            fail()
        }
    }

    private fun consume(source: ImageReader, rotation: Int) {
        if (closed) return
        val image = try {
            source.acquireLatestImage()
        } catch (_: IllegalStateException) {
            fail()
            return
        }
        image?.use {
            val now = SystemClock.elapsedRealtime()
            if (now - lastFrame < 160) return
            lastFrame = now
            val y = image.planes[0]
            if (y.pixelStride != 1) {
                fail()
                return
            }
            val bytes = ByteArray(y.buffer.remaining())
            y.buffer.get(bytes)
            send(image.width, image.height, y.rowStride, rotation, bytes)
        }
    }

    override fun close() {
        handler.post {
            closed = true
            reader?.setOnImageAvailableListener(null, null)
            camera?.close()
            reader?.close()
            worker.quitSafely()
        }
    }
}
