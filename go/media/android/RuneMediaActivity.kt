package dev.rune

import android.Manifest
import android.content.pm.PackageManager
import android.os.Bundle

// Optional Go host for apps that need the camera or microphone. Apps declare
// only the permissions they use and initiate each request from Go.
open class RuneMediaActivity : RuneActivity() {
    private var microphone = 0L
    private var request = 0L
    private var cameraPrompt = 0L
    private var camera: RuneCamera? = null

    private external fun bindHost(bind: Boolean)
    private external fun microphoneResult(token: Long, granted: Boolean)
    private external fun cameraError(id: Long, denied: Boolean)
    private external fun cameraFrame(id: Long, width: Int, height: Int, stride: Int, rotation: Int, bytes: ByteArray)

    override fun onCreate(savedInstanceState: Bundle?) {
        System.loadLibrary(nativeLibraryName())
        bindHost(true)
        super.onCreate(savedInstanceState)
    }

    fun askForMicrophone(token: Long) = runOnUiThread {
        when {
            isFinishing || isDestroyed || microphone != 0L || cameraPrompt != 0L -> microphoneResult(token, false)
            checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED ->
                microphoneResult(token, true)
            else -> {
                microphone = token
                requestPermissions(arrayOf(Manifest.permission.RECORD_AUDIO), MICROPHONE)
            }
        }
    }

    private fun answerMicrophone(granted: Boolean) {
        val token = microphone
        microphone = 0L
        if (token != 0L) microphoneResult(token, granted)
    }

    fun startCamera(id: Long) = runOnUiThread {
        if (isFinishing || isDestroyed || microphone != 0L || cameraPrompt != 0L) {
            cameraError(id, false)
            return@runOnUiThread
        }
        stopCamera(request)
        request = id
        if (checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
            openCamera(id)
        } else {
            cameraPrompt = id
            requestPermissions(arrayOf(Manifest.permission.CAMERA), CAMERA)
        }
    }

    private fun openCamera(id: Long) {
        if (request != id || id == 0L) return
        if (isFinishing || isDestroyed) {
            cameraError(id, false)
            return
        }
        camera = RuneCamera(this, { width, height, stride, rotation, bytes ->
            cameraFrame(id, width, height, stride, rotation, bytes)
        }, { cameraError(id, false) }).also { it.start() }
    }

    fun stopCamera(id: Long) = runOnUiThread {
        if (request == id) {
            request = 0L
            camera?.close()
            camera = null
        }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        val allowed = grantResults.firstOrNull() == PackageManager.PERMISSION_GRANTED
        when (requestCode) {
            MICROPHONE -> answerMicrophone(allowed && permissions.firstOrNull() == Manifest.permission.RECORD_AUDIO)
            CAMERA -> {
                val id = cameraPrompt
                cameraPrompt = 0L
                if (id != 0L && id == request) {
                    if (allowed && permissions.firstOrNull() == Manifest.permission.CAMERA) openCamera(id)
                    else cameraError(id, true)
                }
            }
            else -> super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        }
    }

    override fun onStop() {
        if (request != 0L) {
            cameraError(request, false)
            stopCamera(request)
        }
        super.onStop()
    }

    override fun onDestroy() {
        stopCamera(request)
        answerMicrophone(false)
        bindHost(false)
        super.onDestroy()
    }

    private companion object {
        const val CAMERA = 7150
        const val MICROPHONE = 7151
    }
}
