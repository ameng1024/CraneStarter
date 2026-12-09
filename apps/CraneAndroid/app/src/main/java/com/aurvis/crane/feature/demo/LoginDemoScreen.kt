package com.aurvis.crane.feature.demo

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.storage.SessionStore
import com.aurvis.crane.core.web.WebLinks
import com.aurvis.crane.core.web.openWebPage
import kotlinx.coroutines.launch

/**
 * 登录页：当前只把 Token 写进 SessionStore，接入后端时把 save(...) 换成登录接口即可。
 * 会员页的拦截判断读取同一份 Token，所以登录后回到能力页再点一次即可放行。
 */
@Composable
fun LoginDemoScreen(
    session: SessionStore,
    loggedIn: Boolean,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var account by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    val scope = rememberCoroutineScope()

    DemoPage(title = stringResource(R.string.demo_login_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            if (loggedIn) {
                Text(
                    text = stringResource(R.string.demo_login_signed_in),
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    text = stringResource(R.string.login_signed_in_hint),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(top = 6.dp),
                )
                OutlinedButton(
                    onClick = {
                        scope.launch { session.save(null) }
                        onBack()
                    },
                    modifier = Modifier.fillMaxWidth().padding(top = 14.dp),
                ) {
                    Text(stringResource(R.string.demo_login_logout))
                }
            } else {
                OutlinedTextField(
                    value = account,
                    onValueChange = { account = it },
                    modifier = Modifier.fillMaxWidth(),
                    label = { Text(stringResource(R.string.demo_login_account)) },
                    singleLine = true,
                )
                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
                    label = { Text(stringResource(R.string.demo_login_password)) },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                    isError = password.isNotEmpty() && password.length < MIN_PASSWORD_LENGTH,
                )
                if (password.isNotEmpty() && password.length < MIN_PASSWORD_LENGTH) {
                    Text(
                        text = stringResource(R.string.demo_login_password_rule),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.error,
                        modifier = Modifier.padding(top = 4.dp),
                    )
                }
                PrimaryButton(
                    text = stringResource(R.string.demo_login_action),
                    onClick = {
                        scope.launch { session.save("demo-token") }
                        onBack()
                    },
                    modifier = Modifier.padding(top = 14.dp),
                    enabled = account.isNotBlank() && password.length >= MIN_PASSWORD_LENGTH,
                )
                LoginAgreement(modifier = Modifier.padding(top = 10.dp))
            }
        }
    }
}

private const val MIN_PASSWORD_LENGTH = 6

/**
 * 登录页底部的协议文案：《用户协议》《隐私政策》可点，直接跳官网对应页面。
 * 文案拆成前缀 / 连接词，保证中英文语序都正确。
 */
@Composable
private fun LoginAgreement(modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val prefix = stringResource(R.string.login_agreement_prefix)
    val connector = stringResource(R.string.login_agreement_connector)
    val terms = stringResource(R.string.login_agreement_terms)
    val privacy = stringResource(R.string.login_agreement_privacy)
    val linkStyles = TextLinkStyles(
        style = SpanStyle(
            color = MaterialTheme.colorScheme.secondary,
            textDecoration = TextDecoration.Underline,
        ),
    )

    fun open(slug: String) {
        if (!context.openWebPage(WebLinks.legalUrl(slug))) {
            Toast.makeText(context, R.string.error_no_browser, Toast.LENGTH_SHORT).show()
        }
    }

    val agreement = buildAnnotatedString {
        append(prefix)
        pushLink(
            LinkAnnotation.Clickable(
                tag = "user-agreement",
                styles = linkStyles,
                linkInteractionListener = { open("user-agreement") },
            ),
        )
        append(terms)
        pop()
        append(connector)
        pushLink(
            LinkAnnotation.Clickable(
                tag = "privacy-policy",
                styles = linkStyles,
                linkInteractionListener = { open("privacy-policy") },
            ),
        )
        append(privacy)
        pop()
    }

    Text(
        text = agreement,
        style = MaterialTheme.typography.labelSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = modifier,
    )
}

/** 需要登录才能进入的示例页，由 NavHost 的路由拦截负责放行。 */
@Composable
fun MemberDemoScreen(
    session: SessionStore,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val scope = rememberCoroutineScope()

    DemoPage(title = stringResource(R.string.demo_member_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            Text(
                text = stringResource(R.string.demo_member_body),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurface,
            )
            OutlinedButton(
                onClick = {
                    scope.launch { session.save(null) }
                    onBack()
                },
                modifier = Modifier.fillMaxWidth().padding(top = 14.dp),
            ) {
                Text(stringResource(R.string.demo_login_logout))
            }
        }
    }
}
