package com.aurvis.crane.feature.auth

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.slideInVertically
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.InputTransformation
import androidx.compose.foundation.text.input.OutputTransformation
import androidx.compose.foundation.text.input.TextFieldBuffer
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.byValue
import androidx.compose.foundation.text.input.maxLength
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.Checkbox
import androidx.compose.runtime.MutableState
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import com.aurvis.crane.core.web.LegalReader
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.PageTopBar
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.Warning

/** 只收数字且限长的输入约束，手机号和验证码共用。 */
@Composable
private fun digitsOnly(maxLength: Int): InputTransformation = remember(maxLength) {
    InputTransformation.byValue { _, changed -> changed.filter { it.isDigit() } }.maxLength(maxLength)
}

/** 把每个字符显示成圆点。长度不变，光标位置才和真实文本对得上。 */
private class PasswordOutputTransformation : OutputTransformation {
    override fun TextFieldBuffer.transformOutput() {
        replace(0, length, "•".repeat(length))
    }
}

/**
 * 登录相关页面的表单输入框：只有一条底线，拿到焦点时底线变主色。
 * 左边可以放「+86」，右边放「获取验证码」或密码的显隐按钮。
 */
@Composable
fun UnderlineField(
    state: TextFieldState,
    placeholder: String,
    modifier: Modifier = Modifier,
    leading: (@Composable () -> Unit)? = null,
    trailing: (@Composable () -> Unit)? = null,
    keyboardType: KeyboardType = KeyboardType.Text,
    imeAction: ImeAction = ImeAction.Next,
    isPassword: Boolean = false,
    inputTransformation: InputTransformation? = null,
) {
    var focused by remember { mutableStateOf(false) }
    val keyboard = LocalSoftwareKeyboardController.current
    val focusManager = LocalFocusManager.current
    val passwordOutput = remember { PasswordOutputTransformation() }

    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        leading?.invoke()
        BasicTextField(
            state = state,
            modifier = Modifier
                .weight(1f)
                .onFocusChanged { focused = it.isFocused }
                .padding(top = 8.dp, bottom = 4.dp),
            textStyle = TextStyle(
                fontSize = 16.sp,
                color = MaterialTheme.colorScheme.onSurface,
            ),
            keyboardOptions = KeyboardOptions(
                keyboardType = keyboardType,
                imeAction = imeAction,
                capitalization = if (keyboardType == KeyboardType.Text) {
                    KeyboardCapitalization.Words
                } else {
                    KeyboardCapitalization.None
                },
                autoCorrect = keyboardType == KeyboardType.Text,
            ),
            onKeyboardAction = { performDefault ->
                performDefault()
                // 键盘上的「下一项」把焦点交给下一个输入框，「完成」直接收起键盘，给下面的按钮让位
                if (imeAction == ImeAction.Next) {
                    focusManager.moveFocus(FocusDirection.Down)
                } else {
                    keyboard?.hide()
                }
            },
            lineLimits = TextFieldLineLimits.SingleLine,
            inputTransformation = inputTransformation,
            outputTransformation = if (isPassword) passwordOutput else null,
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            decorator = { innerTextField ->
                Box(contentAlignment = Alignment.CenterStart) {
                    if (state.text.isEmpty()) {
                        Text(
                            text = placeholder,
                            style = TextStyle(
                                fontSize = 16.sp,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            ),
                            maxLines = 1,
                        )
                    }
                    innerTextField()
                }
            },
        )
        trailing?.invoke()
    }

    HorizontalDivider(
        modifier = Modifier.padding(top = 16.dp),
        thickness = 1.dp,
        color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outline,
    )
}

/** 手机号输入：左边固定「+86」，只收 11 位数字。 */
@Composable
fun PhoneField(
    state: TextFieldState,
    placeholder: String,
    modifier: Modifier = Modifier,
    imeAction: ImeAction = ImeAction.Next,
) {
    UnderlineField(
        state = state,
        placeholder = placeholder,
        modifier = modifier,
        leading = {
            Text(
                text = stringResource(R.string.auth_phone_code),
                style = TextStyle(fontSize = 16.sp, color = MaterialTheme.colorScheme.primary),
                modifier = Modifier.padding(end = 24.dp),
            )
        },
        keyboardType = KeyboardType.Phone,
        imeAction = imeAction,
        inputTransformation = digitsOnly(maxLength = 11),
    )
}

/** 验证码输入：右边是「获取验证码」，倒计时和发送中的文案由调用方给。 */
@Composable
fun CodeField(
    state: TextFieldState,
    actionText: String,
    actionEnabled: Boolean,
    onAction: () -> Unit,
    placeholder: String,
    modifier: Modifier = Modifier,
    imeAction: ImeAction = ImeAction.Done,
) {
    UnderlineField(
        state = state,
        placeholder = placeholder,
        modifier = modifier,
        trailing = {
            Text(
                text = actionText,
                style = TextStyle(
                    fontSize = 14.sp,
                    color = if (actionEnabled) Warning else MaterialTheme.colorScheme.onSurfaceVariant,
                ),
                modifier = Modifier
                    .clip(CircleShape)
                    .clickable(enabled = actionEnabled, onClick = onAction)
                    .padding(vertical = 8.dp),
            )
        },
        keyboardType = KeyboardType.Number,
        imeAction = imeAction,
        inputTransformation = digitsOnly(maxLength = 6),
    )
}

/** 密码输入：右边是显隐按钮，默认用圆点遮住。 */
@Composable
fun PasswordField(
    state: TextFieldState,
    placeholder: String,
    modifier: Modifier = Modifier,
    imeAction: ImeAction = ImeAction.Done,
) {
    var visible by rememberSaveable { mutableStateOf(false) }

    UnderlineField(
        state = state,
        placeholder = placeholder,
        modifier = modifier,
        trailing = {
            IconButton(
                onClick = { visible = !visible },
                modifier = Modifier.size(40.dp),
            ) {
                Icon(
                    painter = painterResource(
                        if (visible) R.drawable.ic_auth_eye_off else R.drawable.ic_auth_eye,
                    ),
                    contentDescription = stringResource(
                        if (visible) R.string.auth_password_hide else R.string.auth_password_show,
                    ),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.size(20.dp),
                )
            }
        },
        keyboardType = KeyboardType.Password,
        imeAction = imeAction,
        isPassword = !visible,
    )
}

/** 普通文本输入，限长，比如昵称。 */
@Composable
fun PlainField(
    state: TextFieldState,
    placeholder: String,
    maxLength: Int,
    modifier: Modifier = Modifier,
    keyboardType: KeyboardType = KeyboardType.Text,
    imeAction: ImeAction = ImeAction.Done,
) {
    val transformation = remember(maxLength) {
        InputTransformation.byValue { _, changed -> changed }.maxLength(maxLength)
    }
    UnderlineField(
        state = state,
        placeholder = placeholder,
        modifier = modifier,
        keyboardType = keyboardType,
        imeAction = imeAction,
        inputTransformation = transformation,
    )
}

/**
 * 带入场动画的表单页：左上角返回，大标题，下面是表单。
 * 上滑动画每次进页面播一次；[withFadeIn] 再叠一层淡入。
 * 整页可滚动并给键盘让位，字段多的页面按钮不会被键盘盖住。
 */
@Composable
fun AuthPage(
    title: String,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
    withFadeIn: Boolean = false,
    content: @Composable () -> Unit,
) {
    // 进页面只播一次；旋转或进程重建后不再重播
    var played by rememberSaveable { mutableStateOf(false) }
    val animationState = remember { MutableTransitionState(played) }
    LaunchedEffect(Unit) {
        animationState.targetState = true
        played = true
    }
    val fade = if (withFadeIn) fadeIn(animationSpec = tween(durationMillis = 400)) else EnterTransition.None

    Column(
        modifier = modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.surface)
            .imePadding(),
    ) {
        PageTopBar(title = title, onBack = onBack)
        AnimatedVisibility(
            visibleState = animationState,
            modifier = Modifier.weight(1f),
            enter = slideInVertically(
                initialOffsetY = { it },
                animationSpec = tween(durationMillis = 400),
            ) + fade,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 32.dp)
                    .padding(top = 16.dp, bottom = 24.dp),
            ) {
                content()
            }
        }
    }
}

/**
 * 表单下面的一块提示位：本地调试时回显验证码，失败时给出原因。
 * 没内容时也保留一点高度，报错出现时下面的协议和按钮不会跳。
 */
@Composable
fun AuthFormNotice(state: AuthFormState, modifier: Modifier = Modifier, notice: String? = null) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .heightIn(min = 44.dp)
            .padding(top = 10.dp),
    ) {
        val message = notice ?: state.debugCode?.let { stringResource(R.string.auth_debug_code, it) }
        if (message != null) {
            AuthNoticeBanner(message)
        }
        val error = state.error
        if (error != null) {
            AuthErrorText(error)
        }
    }
}

/** 成功提示条：本地回显验证码、密码重置成功时用。 */
@Composable
fun AuthNoticeBanner(message: String, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.medium)
            .background(Success.copy(alpha = 0.12f))
            .padding(horizontal = 14.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(9.dp),
    ) {
        Icon(
            imageVector = Icons.Filled.CheckCircle,
            contentDescription = null,
            tint = Success,
            modifier = Modifier.size(16.dp),
        )
        Text(
            text = message,
            style = MaterialTheme.typography.bodySmall,
            color = Success,
        )
    }
}

/** 表单里的失败原因：一行红字，服务器文案原样展示。 */
@Composable
fun AuthErrorText(message: String, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(9.dp),
    ) {
        Icon(
            imageVector = Icons.Filled.Warning,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.error,
            modifier = Modifier.size(16.dp),
        )
        Text(
            text = message,
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.error,
        )
    }
}

/**
 * 主按钮下面的一行文字入口，比如「去注册 | 忘记密码」。
 * 传了 [onMessage] 时左边也是一个可点的按钮，中间用竖线隔开；不传就是一句灰字加一个可点的动作。
 */
@Composable
fun AuthTextLinks(
    message: String,
    action: String,
    onAction: () -> Unit,
    modifier: Modifier = Modifier,
    onMessage: (() -> Unit)? = null,
    messageColor: Color = MaterialTheme.colorScheme.onSurfaceVariant,
) {
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(top = 20.dp),
        horizontalArrangement = Arrangement.Center,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onMessage != null) {
            TextButton(
                onClick = onMessage,
                colors = ButtonDefaults.textButtonColors(contentColor = messageColor),
                contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
            ) {
                Text(message, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
            }
            Text(
                text = "|",
                style = MaterialTheme.typography.bodyMedium,
                color = muted,
                modifier = Modifier.padding(horizontal = 8.dp),
            )
        } else {
            Text(
                text = message,
                style = MaterialTheme.typography.bodyMedium,
                color = muted,
                fontWeight = FontWeight.Medium,
            )
        }
        TextButton(
            onClick = onAction,
            colors = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.primary),
            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
        ) {
            Text(
                text = action,
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.Medium,
            )
        }
    }
}

@Composable
internal fun AuthAgreementText(prefix: String) {
    var document by rememberSaveable { mutableStateOf<String?>(null) }
    document?.let { LegalReader(it) { document = null } }
    val connector = stringResource(R.string.auth_agreement_connector)
    val terms = stringResource(R.string.auth_agreement_terms)
    val privacy = stringResource(R.string.auth_agreement_privacy)
    val linkStyles = TextLinkStyles(
        style = SpanStyle(color = MaterialTheme.colorScheme.primary, textDecoration = TextDecoration.None),
    )

    val text = buildAnnotatedString {
        append(prefix)
        pushLink(
            LinkAnnotation.Clickable(
                tag = "user-agreement",
                styles = linkStyles,
                linkInteractionListener = { document = "user-agreement" },
            ),
        )
        append(terms)
        pop()
        append(connector)
        pushLink(
            LinkAnnotation.Clickable(
                tag = "privacy-policy",
                styles = linkStyles,
                linkInteractionListener = { document = "privacy-policy" },
            ),
        )
        append(privacy)
        pop()
    }

    Text(
        text = text,
        style = MaterialTheme.typography.bodyMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

@Composable
fun AuthAgreement(consent: MutableState<Boolean>, modifier: Modifier = Modifier) {
    val description = stringResource(R.string.auth_agreement_checkbox)
    Row(modifier = modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Checkbox(
            checked = consent.value,
            onCheckedChange = { consent.value = it },
            modifier = Modifier.semantics { contentDescription = description },
        )
        AuthAgreementText(stringResource(R.string.auth_agreement_prefix))
    }
}

/**
 * 登录页的整宽按钮：48dp 高的胶囊。[outlined] 是描边的次要按钮。
 * 禁用时保留一层淡主色，不用 Material 默认的灰，和品牌色对得上。
 */
@Composable
fun AuthButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    outlined: Boolean = false,
    enabled: Boolean = true,
    loading: Boolean = false,
) {
    val buttonModifier = modifier
        .fillMaxWidth()
        .height(48.dp)

    if (outlined) {
        // 描边按钮的文字和边框取当正文色用的那一阶品牌色，亮色主题下也看得清
        val accent = MaterialTheme.colorScheme.secondary
        OutlinedButton(
            onClick = onClick,
            modifier = buttonModifier,
            enabled = enabled && !loading,
            shape = CircleShape,
            border = BorderStroke(1.dp, accent),
            colors = ButtonDefaults.outlinedButtonColors(contentColor = accent),
        ) {
            ButtonContent(text = text, loading = loading, color = accent)
        }
    } else {
        val primary = MaterialTheme.colorScheme.primary
        val onPrimary = MaterialTheme.colorScheme.onPrimary
        Button(
            onClick = onClick,
            modifier = buttonModifier,
            enabled = enabled && !loading,
            shape = CircleShape,
            colors = ButtonDefaults.buttonColors(
                containerColor = primary,
                contentColor = onPrimary,
                disabledContainerColor = primary.copy(alpha = 0.35f),
                disabledContentColor = onPrimary.copy(alpha = 0.7f),
            ),
        ) {
            ButtonContent(text = text, loading = loading, color = onPrimary)
        }
    }
}

@Composable
private fun ButtonContent(text: String, loading: Boolean, color: Color) {
    if (loading) {
        CircularProgressIndicator(
            modifier = Modifier.size(20.dp),
            strokeWidth = 2.dp,
            color = color,
        )
    } else {
        Text(text = text, style = MaterialTheme.typography.titleMedium)
    }
}
