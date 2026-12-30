using System;

namespace Kdsync
{
    public interface IMessage
    {
        void MergeFrom(ref ParseContext ctx);
        void RaiseChanged();
        void ClearChanged();
        void ClearPersistChanged();
        void Write(JsonWriter writer);

        void WriteTo(ref WriteContext ctx);
        int CalculateSize();
        void WriteChangeTo(ref WriteContext ctx);
        int CalculateChangeSize();
        void WritePersistChangeTo(ref WriteContext ctx);
        int CalculatePersistChangeSize();
    }

    [Flags]
    public enum ChangedType
    {
        None = 0,
        Sync = 1,
        Persist = 2,
        SyncAndPersist = Sync | Persist,
    }

    public delegate void ChangedFunc(ChangedType type);

    public sealed class MessageType<T>
        where T : class, IMessage
    {
        public Action<T, ChangedFunc> SetChangedParent { get; }

        public Func<T, bool> CheckChangedParent { get; }

        public Action<T> ClearChangedParent { get; }

        public MessageType(Action<T, ChangedFunc> setChangedParent, Func<T, bool> checkChangedParent, Action<T> clearChangedParent)
        {
            SetChangedParent = setChangedParent;
            CheckChangedParent = checkChangedParent;
            ClearChangedParent = clearChangedParent;
        }
    }
}
