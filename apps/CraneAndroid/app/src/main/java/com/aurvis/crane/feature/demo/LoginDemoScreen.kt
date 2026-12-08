package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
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
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.storage.SessionStore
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
                Text(
                    text = stringResource(R.string.login_agreement),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(top = 10.dp),
                )
            }
        }
    }
}

private const val MIN_PASSWORD_LENGTH = 6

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
