package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.List
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.core.database.DemoNote
import com.aurvis.crane.core.database.DemoNoteDao
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.EmptyState
import com.aurvis.crane.core.design.PrimaryButton
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch

class DatabaseDemoViewModel(private val dao: DemoNoteDao) : ViewModel() {
    val notes = dao.observeAll()
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), emptyList())

    fun add(text: String) {
        if (text.isBlank()) return
        viewModelScope.launch { dao.insert(DemoNote(text = text.trim())) }
    }

    fun delete(note: DemoNote) {
        viewModelScope.launch { dao.delete(note) }
    }

    fun clear() {
        viewModelScope.launch { dao.clear() }
    }
}

/**
 * Room 示例：写入、删除、清空都走 Dao，列表由 Flow 驱动，UI 不做手动刷新。
 */
@Composable
fun DatabaseDemoScreen(
    dao: DemoNoteDao,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: DatabaseDemoViewModel = viewModel(
        factory = viewModelFactory {
            initializer { DatabaseDemoViewModel(dao) }
        }
    )
    val notes by viewModel.notes.collectAsStateWithLifecycle()
    var input by remember { mutableStateOf("") }

    DemoPage(title = stringResource(R.string.demo_database_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            OutlinedTextField(
                value = input,
                onValueChange = { input = it },
                modifier = Modifier.fillMaxWidth(),
                label = { Text(stringResource(R.string.demo_database_hint)) },
                singleLine = true,
            )
            PrimaryButton(
                text = stringResource(R.string.demo_database_add),
                onClick = {
                    viewModel.add(input)
                    input = ""
                },
                modifier = Modifier.padding(top = 12.dp),
                enabled = input.isNotBlank(),
            )
            OutlinedButton(
                onClick = { viewModel.clear() },
                modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
                enabled = notes.isNotEmpty(),
            ) {
                Text(stringResource(R.string.demo_database_clear))
            }
        }

        CraneCard {
            if (notes.isEmpty()) {
                EmptyState(
                    icon = Icons.Filled.List,
                    title = stringResource(R.string.demo_database_empty),
                )
            } else {
                Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    notes.forEachIndexed { index, note ->
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                text = note.text,
                                modifier = Modifier.weight(1f),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurface,
                            )
                            IconButton(
                                onClick = { viewModel.delete(note) },
                                modifier = Modifier.size(36.dp),
                            ) {
                                Icon(
                                    imageVector = Icons.Filled.Delete,
                                    contentDescription = stringResource(R.string.demo_database_clear),
                                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                                    modifier = Modifier.size(18.dp),
                                )
                            }
                        }
                        if (index < notes.lastIndex) {
                            HorizontalDivider(
                                color = MaterialTheme.colorScheme.outline.copy(alpha = 0.5f),
                            )
                        }
                    }
                }
            }
        }
    }
}
