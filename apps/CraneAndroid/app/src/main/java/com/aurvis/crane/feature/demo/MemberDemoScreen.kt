package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.storage.SessionStore
import kotlinx.coroutines.launch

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
                    scope.launch { session.clear() }
                    onBack()
                },
                modifier = Modifier.fillMaxWidth().padding(top = 14.dp),
            ) {
                Text(stringResource(R.string.demo_login_logout))
            }
        }
    }
}
