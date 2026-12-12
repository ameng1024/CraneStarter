package com.aurvis.crane.feature.auth

import android.app.Activity
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** 验证码表单共用的状态：发码、倒计时、提交、错误，以及这一步是否已经完成。 */
data class AuthFormState(
    val sendingCode: Boolean = false,
    val cooldown: Int = 0,
    val debugCode: String? = null,
    val submitting: Boolean = false,
    val error: String? = null,
    val done: Boolean = false,
)

/**
 * 验证码表单的共用逻辑：发码后按服务端给的秒数倒计时，提交只允许一次在途。
 * 登录、注册、重置密码几个 ViewModel 各持有一份，自己只写校验和请求。
 */
private class AuthForm(
    private val scope: CoroutineScope,
    private val messageOf: (Throwable) -> String,
) {
    private val _state = MutableStateFlow(AuthFormState())
    val state: StateFlow<AuthFormState> = _state.asStateFlow()
    private var ticker: Job? = null

    fun sendCode(request: suspend () -> ResetCodeTicket) {
        val current = _state.value
        if (current.sendingCode || current.cooldown > 0) return
        _state.value = current.copy(sendingCode = true, error = null)
        scope.launch {
            try {
                val ticket = request()
                _state.update {
                    it.copy(
                        sendingCode = false,
                        debugCode = ticket.debugCode,
                        cooldown = ticket.cooldown.coerceAtLeast(0),
                    )
                }
                startCooldown()
            } catch (error: CancellationException) {
                throw error
            } catch (error: Throwable) {
                _state.update { it.copy(sendingCode = false, error = messageOf(error)) }
            }
        }
    }

    fun submit(request: suspend () -> Unit) {
        if (_state.value.submitting) return
        _state.update { it.copy(submitting = true, error = null) }
        scope.launch {
            try {
                request()
                _state.update { it.copy(submitting = false, done = true) }
            } catch (error: CancellationException) {
                throw error
            } catch (error: Throwable) {
                _state.update { it.copy(submitting = false, error = messageOf(error)) }
            }
        }
    }

    /** 本地校验没过：不发请求，直接把原因写到页面上。 */
    fun fail(message: String) {
        _state.update { it.copy(error = message) }
    }

    fun clearError() {
        if (_state.value.error != null) _state.update { it.copy(error = null) }
    }

    private fun startCooldown() {
        ticker?.cancel()
        ticker = scope.launch {
            while (_state.value.cooldown > 0) {
                delay(1_000)
                _state.update { it.copy(cooldown = (it.cooldown - 1).coerceAtLeast(0)) }
            }
        }
    }
}

/** 账号密码登录。 */
class AccountLoginViewModel(private val repository: AuthRepository) : ViewModel() {
    private val form = AuthForm(viewModelScope, repository::messageOf)
    val state: StateFlow<AuthFormState> = form.state

    fun login(account: String, password: String) {
        val issue = AuthValidation.loginAccountIssue(account) ?: AuthValidation.passwordIssue(password)
        if (issue != null) return form.fail(issue)
        form.submit { repository.login(account, password) }
    }

    fun clearError() = form.clearError()
}

/** 手机号验证码登录。 */
class SmsLoginViewModel(private val repository: AuthRepository) : ViewModel() {
    private val form = AuthForm(viewModelScope, repository::messageOf)
    val state: StateFlow<AuthFormState> = form.state

    fun sendCode(phone: String) {
        AuthValidation.phoneIssue(phone)?.let { return form.fail(it) }
        form.sendCode { repository.sendPhoneCode(phone, scene = "login") }
    }

    fun login(phone: String, code: String) {
        val issue = AuthValidation.phoneIssue(phone) ?: AuthValidation.codeIssue(code)
        if (issue != null) return form.fail(issue)
        form.submit { repository.loginByPhone(phone, code) }
    }

    fun clearError() = form.clearError()
}

/** 手机号注册，注册即登录。 */
class RegisterViewModel(private val repository: AuthRepository) : ViewModel() {
    private val form = AuthForm(viewModelScope, repository::messageOf)
    val state: StateFlow<AuthFormState> = form.state

    fun sendCode(phone: String) {
        AuthValidation.phoneIssue(phone)?.let { return form.fail(it) }
        form.sendCode { repository.sendPhoneCode(phone, scene = "register") }
    }

    fun register(phone: String, code: String, nickname: String) {
        val issue = AuthValidation.phoneIssue(phone)
            ?: AuthValidation.codeIssue(code)
            ?: AuthValidation.nicknameIssue(nickname)
        if (issue != null) return form.fail(issue)
        form.submit { repository.registerByPhone(phone, code, nickname) }
    }

    fun clearError() = form.clearError()
}

/** 用手机号或邮箱的验证码重置密码。 */
class ResetPasswordViewModel(private val repository: AuthRepository) : ViewModel() {
    private val form = AuthForm(viewModelScope, repository::messageOf)
    val state: StateFlow<AuthFormState> = form.state

    fun sendCode(identity: String) {
        AuthValidation.identityIssue(identity)?.let { return form.fail(it) }
        form.sendCode { repository.sendResetCode(identity) }
    }

    fun reset(identity: String, code: String, newPassword: String, confirmPassword: String) {
        val issue = AuthValidation.identityIssue(identity)
            ?: AuthValidation.codeIssue(code)
            ?: AuthValidation.passwordIssue(newPassword)
            ?: AuthValidation.confirmIssue(newPassword, confirmPassword)
        if (issue != null) return form.fail(issue)
        form.submit { repository.resetPassword(identity, code, newPassword) }
    }

    fun clearError() = form.clearError()
}

/** 账号安全页做完一个动作后要给用户的提示，文案由页面按资源取。 */
enum class AccountNotice { PasswordChanged, Bound, Deleted }

/** 登录入口页的第三方登录：拉起 SDK 授权，交给后端核实；绑过手机号直接登录，没绑过就去绑定页。 */
data class ThirdPartyLoginUiState(
    /** 正在拉起授权，或者等后端核实。 */
    val authorizing: Boolean = false,
    /** 没拿到凭据的原因，页面提示过就清掉。 */
    val failure: ThirdPartyFailureInfo? = null,
    /** 要去绑定手机号了，页面导航过就清掉。 */
    val bindRequired: Boolean = false,
    val error: String? = null,
    val done: Boolean = false,
)

class ThirdPartyLoginViewModel(
    private val repository: AuthRepository,
    private val thirdPartyLogin: ThirdPartyLogin,
) : ViewModel() {
    private val _state = MutableStateFlow(ThirdPartyLoginUiState())
    val state: StateFlow<ThirdPartyLoginUiState> = _state.asStateFlow()

    fun login(activity: Activity?, provider: ThirdPartyProvider) {
        val current = _state.value
        if (current.authorizing || current.bindRequired) return
        if (activity == null) return fail(provider, ThirdPartyFailure.Failed)
        // 没配 AppID、没装对应的 App：不打扰后端，直接告诉用户
        thirdPartyLogin.failureOf(provider)?.let { return fail(provider, it) }
        _state.value = current.copy(authorizing = true, error = null)
        viewModelScope.launch {
            when (val auth = thirdPartyLogin.authorize(provider, activity)) {
                is ThirdPartyAuth.Granted -> verify(provider, auth.credentials)
                is ThirdPartyAuth.Failed -> fail(provider, auth.reason)
            }
        }
    }

    fun consumeFailure() {
        if (_state.value.failure != null) _state.update { it.copy(failure = null) }
    }

    fun consumeBindRequired() {
        if (_state.value.bindRequired) _state.update { it.copy(bindRequired = false) }
    }

    private fun fail(provider: ThirdPartyProvider, reason: ThirdPartyFailure) {
        _state.update { it.copy(authorizing = false, failure = ThirdPartyFailureInfo(provider, reason)) }
    }

    private suspend fun verify(provider: ThirdPartyProvider, credentials: ThirdPartyCredentials) {
        try {
            when (val result = repository.oauthLogin(provider, credentials)) {
                is OAuthLoginResult.SignedIn -> _state.update { it.copy(authorizing = false, done = true) }
                is OAuthLoginResult.BindRequired -> {
                    thirdPartyLogin.pendingBind.save(
                        PendingOAuthBind(
                            provider = provider,
                            nickname = result.nickname,
                            ticket = result.ticket,
                            expiresAtMillis = System.currentTimeMillis() + PendingOAuthBind.VALID_MILLIS,
                        ),
                    )
                    _state.update { it.copy(authorizing = false, bindRequired = true) }
                }
            }
        } catch (error: CancellationException) {
            throw error
        } catch (error: Throwable) {
            _state.update { it.copy(authorizing = false, error = repository.messageOf(error)) }
        }
    }
}

/** 第三方登录后绑定手机号：发码、绑定都要在 ticket 的有效期内完成，绑定即登录。 */
internal class OAuthBindViewModel(
    private val repository: AuthRepository,
    private val session: OAuthBindSession,
) : ViewModel() {
    private val form = AuthForm(viewModelScope, repository::messageOf)

    /** 进页面时拿到的那份授权；为空表示已经过期，只能回去重新授权。 */
    val bindInfo: PendingOAuthBind? = session.peek()
    val state: StateFlow<AuthFormState> = form.state

    fun sendCode(phone: String) {
        val ticket = bindInfo?.ticket ?: return
        AuthValidation.phoneIssue(phone)?.let { return form.fail(it) }
        form.sendCode { repository.sendOAuthBindCode(ticket, phone) }
    }

    fun bind(phone: String, code: String) {
        val ticket = bindInfo?.ticket ?: return
        val issue = AuthValidation.phoneIssue(phone) ?: AuthValidation.codeIssue(code)
        if (issue != null) return form.fail(issue)
        form.submit {
            repository.oauthBind(ticket, phone, code)
            session.clear()
        }
    }

    fun clearError() = form.clearError()

    /** 离开页面时还没绑定成功：这张 ticket 不要了，下次登录重新授权。 */
    override fun onCleared() {
        session.clear()
    }
}

data class AccountSecurityUiState(
    val loading: Boolean = true,
    val overview: AccountOverview? = null,
    val error: String? = null,
    /** 改密码、绑定手机共用的提交中状态。 */
    val submitting: Boolean = false,
    val sendingCode: Boolean = false,
    val cooldown: Int = 0,
    val debugCode: String? = null,
    val notice: AccountNotice? = null,
)

/** 账号安全页：拉概览、改密码、绑定手机；任何一个做成后重新拉一次概览。 */
class AccountSecurityViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(AccountSecurityUiState())
    val state: StateFlow<AccountSecurityUiState> = _state.asStateFlow()
    private var ticker: Job? = null

    init {
        load()
    }

    fun load() {
        viewModelScope.launch {
            try {
                val overview = repository.overview()
                _state.update { it.copy(loading = false, overview = overview, error = null) }
            } catch (error: CancellationException) {
                throw error
            } catch (error: Throwable) {
                _state.update { it.copy(loading = false, error = repository.messageOf(error)) }
            }
        }
    }

    fun changePassword(oldPassword: String, newPassword: String, confirmPassword: String) {
        if (_state.value.submitting) return
        val issue = when {
            oldPassword.isEmpty() -> "请填写当前密码"
            oldPassword == newPassword -> "新密码不能和当前密码相同"
            else -> AuthValidation.passwordIssue(newPassword)
                ?: AuthValidation.confirmIssue(newPassword, confirmPassword)
        }
        if (issue != null) return _state.update { it.copy(error = issue) }
        // 改密后服务端会让所有登录态失效，本机也直接清掉，由页面带着用户回到登录状态
        submit(notice = AccountNotice.PasswordChanged, reload = false) {
            repository.changePassword(oldPassword, newPassword)
            repository.clearSession()
        }
    }

    fun sendBindCode(phone: String) {
        AuthValidation.phoneIssue(phone)?.let { issue ->
            _state.update { it.copy(error = issue) }
            return
        }
        sendCode {
            val ticket = repository.sendBindCode(phone)
            ResetCodeTicket(debugCode = ticket.code.ifBlank { null })
        }
    }

    fun sendBindEmailCode(email: String) = sendCode { repository.sendBindEmailCode(email) }

    private fun sendCode(request: suspend () -> ResetCodeTicket) {
        val current = _state.value
        if (current.sendingCode || current.cooldown > 0) return
        _state.value = current.copy(sendingCode = true, error = null)
        viewModelScope.launch {
            try {
                val ticket = request()
                _state.update {
                    it.copy(
                        sendingCode = false,
                        debugCode = ticket.debugCode,
                        cooldown = ticket.cooldown,
                    )
                }
                startCooldown()
            } catch (error: CancellationException) {
                throw error
            } catch (error: Throwable) {
                _state.update { it.copy(sendingCode = false, error = repository.messageOf(error)) }
            }
        }
    }

    fun bindPhone(phone: String, code: String) {
        if (_state.value.submitting) return
        val issue = AuthValidation.phoneIssue(phone) ?: AuthValidation.codeIssue(code)
        if (issue != null) return _state.update { it.copy(error = issue) }
        submit(notice = AccountNotice.Bound) { repository.bindPhone(phone, code) }
    }

    fun bindEmail(email: String, code: String) {
        if (AuthValidation.codeIssue(code) != null) return
        submit(notice = AccountNotice.Bound) { repository.bindEmail(email, code) }
    }

    fun bindOAuth(provider: ThirdPartyProvider, credentials: ThirdPartyCredentials) {
        submit(notice = AccountNotice.Bound) { repository.bindOAuth(provider, credentials) }
    }

    fun deleteAccount(username: String, password: String) {
        if (username != _state.value.overview?.profile?.username || password.isEmpty()) return
        submit(notice = AccountNotice.Deleted, reload = false) { repository.deleteAccount(username, password) }
    }

    fun consumeNotice() {
        _state.update { it.copy(notice = null) }
    }

    /** 弹窗关掉时把它的报错一起带走，下次打开是干净的。 */
    fun clearError() {
        if (_state.value.error != null) _state.update { it.copy(error = null) }
    }

    private fun submit(notice: AccountNotice, reload: Boolean = true, request: suspend () -> Unit) {
        if (_state.value.submitting) return
        _state.update { it.copy(submitting = true, error = null) }
        viewModelScope.launch {
            try {
                request()
                _state.update { it.copy(submitting = false, notice = notice, cooldown = 0, debugCode = null) }
                if (reload) load()
            } catch (error: CancellationException) {
                throw error
            } catch (error: Throwable) {
                _state.update { it.copy(submitting = false, error = repository.messageOf(error)) }
            }
        }
    }

    private fun startCooldown() {
        ticker?.cancel()
        ticker = viewModelScope.launch {
            while (_state.value.cooldown > 0) {
                delay(1_000)
                _state.update { it.copy(cooldown = (it.cooldown - 1).coerceAtLeast(0)) }
            }
        }
    }


}
