package ru.sla.engineer

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.util.Base64
import net.openid.appauth.AppAuthConfiguration
import net.openid.appauth.AuthState
import net.openid.appauth.AuthorizationException
import net.openid.appauth.AuthorizationRequest
import net.openid.appauth.AuthorizationResponse
import net.openid.appauth.AuthorizationService
import net.openid.appauth.AuthorizationServiceConfiguration
import net.openid.appauth.CodeVerifierUtil
import net.openid.appauth.ResponseTypeValues
import net.openid.appauth.connectivity.ConnectionBuilder
import java.net.HttpURLConnection
import java.net.URL
import org.json.JSONObject
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlin.coroutines.suspendCoroutine

class SignInRequired : Exception()

private fun validEndpoint(value: String): Boolean {
    val uri = Uri.parse(value)
    return uri.isHierarchical && !uri.host.isNullOrEmpty() && uri.userInfo == null &&
        uri.query == null && uri.fragment == null &&
        (uri.scheme == "https" || (BuildConfig.DEBUG && uri.scheme == "http" && uri.host == "127.0.0.1"))
}

class Session(context: Context, private val vault: Vault) {
    private val issuer = BuildConfig.OIDC_ISSUER.trimEnd('/')
    private val redirect = Uri.parse("ru.sla.engineer:/callback")
    val configured = validEndpoint(issuer) && validEndpoint(BuildConfig.API_BASE_URL) && BuildConfig.API_BASE_URL.endsWith('/')
    private val configuration = AuthorizationServiceConfiguration(
        Uri.parse("$issuer/protocol/openid-connect/auth"),
        Uri.parse("$issuer/protocol/openid-connect/token")
    )
    private val service = AuthorizationService(context, AppAuthConfiguration.Builder()
        .setConnectionBuilder(ConnectionBuilder { uri ->
            check(configured && uri == configuration.tokenEndpoint) { "Unexpected token endpoint" }
            (URL(uri.toString()).openConnection() as HttpURLConnection).apply {
                connectTimeout = 15_000
                readTimeout = 15_000
                instanceFollowRedirects = false
            }
        }).build())

    private var state = vault.read("auth")?.let(AuthState::jsonDeserialize) ?: AuthState()
    private var owner = vault.read("owner")
    val hasAccount get() = owner != null
    val signedIn get() = state.isAuthorized || state.refreshToken != null

    fun loginIntent(): Intent {
        check(configured)
        val request = AuthorizationRequest.Builder(configuration, "sla-android", ResponseTypeValues.CODE, redirect)
            .setScope("openid")
            .setPrompt("login")
            .setCodeVerifier(CodeVerifierUtil.generateRandomCodeVerifier())
            .build()
        return service.getAuthorizationRequestIntent(request)
    }

    suspend fun acceptLogin(intent: Intent) {
        val response = AuthorizationResponse.fromIntent(intent) ?: throw SignInRequired()
        val request = response.request
        if (request.clientId != "sla-android" || request.redirectUri != redirect ||
            request.configuration.authorizationEndpoint != configuration.authorizationEndpoint ||
            request.configuration.tokenEndpoint != configuration.tokenEndpoint ||
            request.state == null || request.state != response.state || request.codeVerifierChallengeMethod != "S256") {
            throw SignInRequired()
        }
        val newState = AuthState(response, AuthorizationException.fromIntent(intent))
        suspendCoroutine<Unit> { continuation ->
            service.performTokenRequest(response.createTokenExchangeRequest()) { token, error ->
                if (token == null || error != null) {
                    continuation.resumeWithException(SignInRequired())
                } else {
                    try {
                        val payload = requireNotNull(token.idToken).split('.')[1]
                        val claims = JSONObject(Base64.decode(payload, Base64.URL_SAFE or Base64.NO_WRAP).toString(Charsets.UTF_8))
                        val subject = claims.getString("sub")
                        require(claims.getString("iss") == issuer && subject.isNotBlank())
                        require(owner == null || owner == subject) { "Account differs from the stored queue owner" }
                        newState.update(token, null)
                        vault.write("owner", subject)
                        vault.write("auth", newState.jsonSerializeString())
                        owner = subject
                        state = newState
                        continuation.resume(Unit)
                    } catch (error: Exception) { continuation.resumeWithException(error) }
                }
            }
        }
    }

    suspend fun token(forceRefresh: Boolean = false): String {
        if (!signedIn) throw SignInRequired()
        if (forceRefresh) state.setNeedsTokenRefresh(true)
        return suspendCoroutine { continuation ->
            state.performActionWithFreshTokens(service) { token, _, error ->
                try {
                    vault.write("auth", state.jsonSerializeString())
                    if (token != null && error == null) continuation.resume(token)
                    else if (error == AuthorizationException.GeneralErrors.NETWORK_ERROR) {
                        continuation.resumeWithException(java.io.IOException("Unable to refresh token"))
                    } else continuation.resumeWithException(SignInRequired())
                } catch (failure: Exception) { continuation.resumeWithException(failure) }
            }
        }
    }

    fun clear() {
        state = AuthState()
        owner = null
        vault.clear()
    }
}
