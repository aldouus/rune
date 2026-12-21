#include <jni.h>
#include <pthread.h>
#include <stdint.h>
#include "_cgo_export.h"

// Only JNI references cross the UI thread. A local reference keeps the
// selected Activity alive while the Go worker posts a camera request.
static JavaVM *vm;
static jobject host;
static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;

JNIEXPORT void JNICALL
Java_dev_rune_RuneMediaActivity_bindHost(JNIEnv *env, jobject activity, jboolean bind) {
    pthread_mutex_lock(&lock);
    if (bind) {
        (*env)->GetJavaVM(env, &vm);
        if (host) (*env)->DeleteGlobalRef(env, host);
        host = (*env)->NewGlobalRef(env, activity);
    } else if ((*env)->IsSameObject(env, activity, host)) {
        (*env)->DeleteGlobalRef(env, host);
        host = NULL;
    }
    pthread_mutex_unlock(&lock);
}

static int callActivity(const char *method, jlong id) {
    JNIEnv *env = NULL;
    pthread_mutex_lock(&lock);
    JavaVM *jvm = vm;
    if (!host || !jvm) {
        pthread_mutex_unlock(&lock);
        return 0;
    }
    int attach = (*jvm)->GetEnv(jvm, (void **)&env, JNI_VERSION_1_6) == JNI_EDETACHED;
    if (attach && (*jvm)->AttachCurrentThread(jvm, &env, NULL) != JNI_OK) env = NULL;
    jobject activity = env ? (*env)->NewLocalRef(env, host) : NULL;
    pthread_mutex_unlock(&lock);
    int success = 0;
    if (activity) {
        jclass cls = (*env)->GetObjectClass(env, activity);
        jmethodID call = (*env)->GetMethodID(env, cls, method, "(J)V");
        if (call) (*env)->CallVoidMethod(env, activity, call, (jlong)id);
        success = call && !(*env)->ExceptionCheck(env);
        if (!success) (*env)->ExceptionClear(env);
        (*env)->DeleteLocalRef(env, cls);
        (*env)->DeleteLocalRef(env, activity);
    }
    if (attach && env) (*jvm)->DetachCurrentThread(jvm);
    return success;
}

int runeMediaSetCamera(uint64_t id, int start) {
    return callActivity(start ? "startCamera" : "stopCamera", id);
}

int runeMediaAskMicrophone(uint64_t token) {
    return callActivity("askForMicrophone", (jlong)token);
}

JNIEXPORT void JNICALL
Java_dev_rune_RuneMediaActivity_microphoneResult(JNIEnv *env, jobject activity, jlong token, jboolean granted) {
    runeMediaMicrophoneResult((uint64_t)token, granted);
}

JNIEXPORT void JNICALL
Java_dev_rune_RuneMediaActivity_cameraError(JNIEnv *env, jobject activity, jlong id, jboolean denied) {
    runeMediaCameraError(id, denied);
}

JNIEXPORT void JNICALL
Java_dev_rune_RuneMediaActivity_cameraFrame(JNIEnv *env, jobject activity, jlong id, jint width,
                                            jint height, jint stride, jint rotation, jbyteArray data) {
    if (!data) return;
    jsize len = (*env)->GetArrayLength(env, data);
    jbyte *bytes = (*env)->GetByteArrayElements(env, data, NULL);
    if (bytes) {
        runeMediaCameraFrame(id, width, height, stride, rotation, bytes, len);
        (*env)->ReleaseByteArrayElements(env, data, bytes, JNI_ABORT);
    }
}
