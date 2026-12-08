package com.aurvis.crane.core.database

import android.content.Context
import androidx.room.Dao
import androidx.room.Database
import androidx.room.Delete
import androidx.room.Entity
import androidx.room.Insert
import androidx.room.PrimaryKey
import androidx.room.Query
import androidx.room.Room
import androidx.room.RoomDatabase
import kotlinx.coroutines.flow.Flow

/** 示例实体：首页写入、示例页读写的本地记录。业务表照这个结构放在同一数据库里。 */
@Entity(tableName = "demo_note")
data class DemoNote(
    @PrimaryKey(autoGenerate = true) val id: Long = 0,
    val text: String,
    val createdAt: Long = System.currentTimeMillis(),
)

@Dao
interface DemoNoteDao {
    @Query("SELECT * FROM demo_note ORDER BY createdAt DESC")
    fun observeAll(): Flow<List<DemoNote>>

    @Insert
    suspend fun insert(note: DemoNote)

    @Delete
    suspend fun delete(note: DemoNote)

    @Query("DELETE FROM demo_note")
    suspend fun clear()
}

@Database(entities = [DemoNote::class], version = 1, exportSchema = false)
abstract class CraneDatabase : RoomDatabase() {
    abstract fun demoNoteDao(): DemoNoteDao

    companion object {
        /** 增删表结构时递增 version 并写 Migration，不要用 fallbackToDestructiveMigration。 */
        fun create(context: Context): CraneDatabase = Room.databaseBuilder(
            context.applicationContext,
            CraneDatabase::class.java,
            "crane.db",
        ).build()
    }
}
