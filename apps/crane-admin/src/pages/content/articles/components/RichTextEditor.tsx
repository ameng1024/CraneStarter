import {
  BoldOutlined,
  ClearOutlined,
  CodeOutlined,
  ItalicOutlined,
  LinkOutlined,
  OrderedListOutlined,
  RedoOutlined,
  StrikethroughOutlined,
  UnderlineOutlined,
  UndoOutlined,
  UnorderedListOutlined,
} from '@ant-design/icons';
import Placeholder from '@tiptap/extension-placeholder';
import { EditorContent, useEditor } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import { Button, Select, Space, Tooltip } from 'antd';
import type { FC } from 'react';
import { useEffect, useState } from 'react';
import './rich-text-editor.css';

type RichTextEditorProps = {
  value?: string;
  onChange?: (value: string) => void;
  placeholder?: string;
};

const headingOptions = [
  { label: '正文', value: 'paragraph' },
  { label: '标题 1', value: 'h1' },
  { label: '标题 2', value: 'h2' },
  { label: '标题 3', value: 'h3' },
];

const RichTextEditor: FC<RichTextEditorProps> = ({
  value,
  onChange,
  placeholder = '在这里写正文，支持加粗、标题、列表、引用和链接…',
}) => {
  const [charCount, setCharCount] = useState(0);

  const editor = useEditor({
    extensions: [
      StarterKit.configure({
        heading: { levels: [1, 2, 3] },
        link: {
          openOnClick: false,
          autolink: true,
          HTMLAttributes: { rel: 'noopener noreferrer', target: '_blank' },
        },
      }),
      Placeholder.configure({ placeholder }),
    ],
    content: value || '',
    shouldRerenderOnTransaction: true,
    editorProps: {
      attributes: { class: 'rte-prosemirror' },
    },
    onUpdate: ({ editor: instance }) => {
      setCharCount(instance.getText().trim().length);
      onChange?.(instance.getHTML());
    },
  });

  useEffect(() => {
    if (!editor) return;
    const next = value || '';
    if (next !== editor.getHTML()) {
      editor.commands.setContent(next, { emitUpdate: false });
    }
    setCharCount(editor.getText().trim().length);
  }, [editor, value]);

  if (!editor) return null;

  const headingValue = editor.isActive('heading', { level: 1 })
    ? 'h1'
    : editor.isActive('heading', { level: 2 })
      ? 'h2'
      : editor.isActive('heading', { level: 3 })
        ? 'h3'
        : 'paragraph';

  const setHeading = (next: string) => {
    const chain = editor.chain().focus();
    if (next === 'paragraph') {
      chain.setParagraph().run();
      return;
    }
    const level = Number(next.replace('h', '')) as 1 | 2 | 3;
    chain.toggleHeading({ level }).run();
  };

  const setLink = () => {
    if (editor.isActive('link')) {
      editor.chain().focus().unsetLink().run();
      return;
    }
    const href = window.prompt('请输入链接地址', 'https://');
    if (!href) return;
    const normalized = /^https?:\/\//i.test(href) ? href : `https://${href}`;
    editor
      .chain()
      .focus()
      .extendMarkRange('link')
      .setLink({ href: normalized })
      .run();
  };

  const buttonProps = (active: boolean) => ({
    type: (active ? 'primary' : 'text') as 'primary' | 'text',
    size: 'small' as const,
  });

  return (
    <div className="rte-shell">
      <div
        className="rte-toolbar"
        onMouseDown={(event) => event.preventDefault()}
      >
        <Space size={8} wrap>
          <Space size={2}>
            <Select
              size="small"
              value={headingValue}
              options={headingOptions}
              onChange={setHeading}
              style={{ width: 88 }}
            />
          </Space>
          <Space size={2}>
            <Tooltip title="加粗">
              <Button
                aria-label="加粗"
                {...buttonProps(editor.isActive('bold'))}
                icon={<BoldOutlined />}
                onClick={() => editor.chain().focus().toggleBold().run()}
              />
            </Tooltip>
            <Tooltip title="斜体">
              <Button
                aria-label="斜体"
                {...buttonProps(editor.isActive('italic'))}
                icon={<ItalicOutlined />}
                onClick={() => editor.chain().focus().toggleItalic().run()}
              />
            </Tooltip>
            <Tooltip title="下划线">
              <Button
                aria-label="下划线"
                {...buttonProps(editor.isActive('underline'))}
                icon={<UnderlineOutlined />}
                onClick={() => editor.chain().focus().toggleUnderline().run()}
              />
            </Tooltip>
            <Tooltip title="删除线">
              <Button
                aria-label="删除线"
                {...buttonProps(editor.isActive('strike'))}
                icon={<StrikethroughOutlined />}
                onClick={() => editor.chain().focus().toggleStrike().run()}
              />
            </Tooltip>
          </Space>
          <Space size={2}>
            <Tooltip title="无序列表">
              <Button
                aria-label="无序列表"
                {...buttonProps(editor.isActive('bulletList'))}
                icon={<UnorderedListOutlined />}
                onClick={() => editor.chain().focus().toggleBulletList().run()}
              />
            </Tooltip>
            <Tooltip title="有序列表">
              <Button
                aria-label="有序列表"
                {...buttonProps(editor.isActive('orderedList'))}
                icon={<OrderedListOutlined />}
                onClick={() => editor.chain().focus().toggleOrderedList().run()}
              />
            </Tooltip>
            <Tooltip title="引用">
              <Button
                aria-label="引用"
                {...buttonProps(editor.isActive('blockquote'))}
                onClick={() => editor.chain().focus().toggleBlockquote().run()}
              >
                引用
              </Button>
            </Tooltip>
            <Tooltip title="代码块">
              <Button
                aria-label="代码块"
                {...buttonProps(editor.isActive('codeBlock'))}
                icon={<CodeOutlined />}
                onClick={() => editor.chain().focus().toggleCodeBlock().run()}
              />
            </Tooltip>
          </Space>
          <Space size={2}>
            <Tooltip title={editor.isActive('link') ? '取消链接' : '添加链接'}>
              <Button
                {...buttonProps(editor.isActive('link'))}
                icon={<LinkOutlined />}
                onClick={setLink}
              />
            </Tooltip>
            <Tooltip title="清除格式">
              <Button
                aria-label="清除格式"
                {...buttonProps(false)}
                icon={<ClearOutlined />}
                onClick={() =>
                  editor.chain().focus().unsetAllMarks().clearNodes().run()
                }
              />
            </Tooltip>
          </Space>
          <Space size={2}>
            <Tooltip title="撤销">
              <Button
                aria-label="撤销"
                {...buttonProps(false)}
                icon={<UndoOutlined />}
                disabled={!editor.can().undo()}
                onClick={() => editor.chain().focus().undo().run()}
              />
            </Tooltip>
            <Tooltip title="重做">
              <Button
                aria-label="重做"
                {...buttonProps(false)}
                icon={<RedoOutlined />}
                disabled={!editor.can().redo()}
                onClick={() => editor.chain().focus().redo().run()}
              />
            </Tooltip>
          </Space>
        </Space>
      </div>
      <EditorContent editor={editor} />
      <div className="rte-footer">{charCount} 字</div>
    </div>
  );
};

export default RichTextEditor;
