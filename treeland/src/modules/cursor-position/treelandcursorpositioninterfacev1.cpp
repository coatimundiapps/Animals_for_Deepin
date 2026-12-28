// Copyright (C) 2026 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: Apache-2.0 OR LGPL-3.0-only OR GPL-2.0-only OR GPL-3.0-only

#include "treelandcursorpositioninterfacev1.h"

#include "qwayland-server-treeland-cursor-position-unstable-v1.h"

#include <wcursor.h>
#include <wayland-server-core.h>

WAYLIB_SERVER_USE_NAMESPACE

class TreelandCursorPositionInterfaceV1Private
    : public QtWaylandServer::treeland_cursor_position_v1
{
public:
    explicit TreelandCursorPositionInterfaceV1Private(TreelandCursorPositionInterfaceV1 *_q);

    wl_global *global() const { return m_global; }

    TreelandCursorPositionInterfaceV1 *q = nullptr;

protected:
    void bind_resource(Resource *resource) override
    {
        if (q)
            q->sendCurrent(resource->handle);
    }

    void destroy(Resource *resource) override
    {
        wl_resource_destroy(resource->handle);
    }
};

TreelandCursorPositionInterfaceV1Private::TreelandCursorPositionInterfaceV1Private(
    TreelandCursorPositionInterfaceV1 *_q)
    : QtWaylandServer::treeland_cursor_position_v1()
    , q(_q)
{
}

TreelandCursorPositionInterfaceV1::TreelandCursorPositionInterfaceV1(QObject *parent)
    : QObject(parent)
    , d(std::make_unique<TreelandCursorPositionInterfaceV1Private>(this))
{
}

TreelandCursorPositionInterfaceV1::~TreelandCursorPositionInterfaceV1() = default;

QByteArrayView TreelandCursorPositionInterfaceV1::interfaceName() const
{
    return d->interfaceName();
}

void TreelandCursorPositionInterfaceV1::create(WServer *server)
{
    d->init(server->handle(), InterfaceVersion);
}

void TreelandCursorPositionInterfaceV1::destroy([[maybe_unused]] WServer *server)
{
    d->globalRemove();
}

wl_global *TreelandCursorPositionInterfaceV1::global() const
{
    return d->global();
}

void TreelandCursorPositionInterfaceV1::setCursor(WCursor *cursor)
{
    disconnect(m_cursorConnection);
    disconnect(m_buttonsConnection);
    m_cursorConnection = QMetaObject::Connection();
    m_buttonsConnection = QMetaObject::Connection();
    if (!cursor)
        return;

    // QPointer guards against the cursor being destroyed first.
    QPointer<WCursor> guarded(cursor);
    m_cursorConnection = connect(cursor, &WCursor::positionChanged, this, [this, guarded] {
        if (guarded)
            updatePosition(guarded);
    });
    m_buttonsConnection = connect(cursor, &WCursor::buttonsChanged, this, [this, guarded] {
        if (guarded)
            updateButtons(guarded);
    });
    updatePosition(cursor);
    updateButtons(cursor);
}

void TreelandCursorPositionInterfaceV1::updatePosition(WCursor *cursor)
{
    if (!cursor)
        return;
    m_position = cursor->position();
    for (const auto &resource : d->resourceMap())
        sendPositionTo(resource->handle, m_position);
}

void TreelandCursorPositionInterfaceV1::updateButtons(WCursor *cursor)
{
    if (!cursor)
        return;
    m_buttons = static_cast<uint32_t>(static_cast<int>(cursor->state()) & static_cast<int>(Qt::LeftButton | Qt::RightButton | Qt::MiddleButton));
    for (const auto &resource : d->resourceMap())
        sendButtonsTo(resource->handle, m_buttons);
}

void TreelandCursorPositionInterfaceV1::sendCurrent(wl_resource *resource) const
{
    sendPositionTo(resource, m_position);
    sendButtonsTo(resource, m_buttons);
}

void TreelandCursorPositionInterfaceV1::sendPositionTo(wl_resource *resource, const QPointF &pos) const
{
    d->send_position(resource, wl_fixed_from_double(pos.x()), wl_fixed_from_double(pos.y()));
}

void TreelandCursorPositionInterfaceV1::sendButtonsTo(wl_resource *resource, uint32_t mask) const
{
    d->send_buttons(resource, mask);
}

#include "treelandcursorpositioninterfacev1.moc"
