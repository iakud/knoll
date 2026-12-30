using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Kds;
using Kdsync;

namespace KdsTest
{
    public static class Example
    {
        private static All _all = new All(0);

        static Example()
        {
            Initialize();
            Console.Out.WriteLine($"Initialized");
        }

        public static void Initialize()
        {
            _all.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Changed");
            // types
            _all.Types.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Types.Changed");
            _all.Types.ItemData.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Types.ItemData.Changed");
            // lists
            _all.Lists.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.Changed");
            _all.Lists.Int32List.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.Int32List.Changed");
            _all.Lists.Int64List.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.Int64List.Changed");
            _all.Lists.FloatList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.FloatList.Changed");
            _all.Lists.DoubleList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.DoubleList.Changed");
            _all.Lists.BoolList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.BoolList.Changed");
            _all.Lists.StringList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.StringList.Changed");
            _all.Lists.TimestampList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.TimestampList.Changed");
            _all.Lists.DurationList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.DurationList.Changed");
            _all.Lists.EmptyList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.EmptyList.Changed");
            _all.Lists.EnumList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.EnumList.Changed");
            _all.Lists.ItemList.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Lists.ItemList.Changed");
            // maps
            _all.Maps.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Changed");
            _all.Maps.Int32Int32Map.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int32Int32Map.Changed");
            _all.Maps.Int64Int64Map.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int64Int64Map.Changed");
            // nosync: _all.Maps.Uint32Uint32Map.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Uint32Uint32Map.Changed");
            _all.Maps.Uint64Uint64Map.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Uint64Uint64Map.Changed");
            _all.Maps.BoolFloatMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.BoolFloatMap.Changed");
            _all.Maps.StringDoubleMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.StringDoubleMap.Changed");
            _all.Maps.Int32BoolMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int32BoolMap.Changed");
            _all.Maps.Int64StringMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int64StringMap.Changed");
            _all.Maps.Uint32BytesMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Uint32BytesMap.Changed");
            _all.Maps.Uint64TimestampMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Uint64TimestampMap.Changed");
            _all.Maps.BoolDurationMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.BoolDurationMap.Changed");
            _all.Maps.StringEmptyMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.StringEmptyMap.Changed");
            _all.Maps.Int32ItemTypeMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int32ItemTypeMap.Changed");
            _all.Maps.Int64ItemDataMap.OnChanged += (sender, e) => Console.Out.WriteLine($"All.Maps.Int64ItemDataMap.Changed");
        }

        [UnmanagedCallersOnly(EntryPoint = "merge_from", CallConvs = new[] { typeof(CallConvCdecl) })]
        public static int MergeFrom(IntPtr dataPtr, int length)
        {
            try
            {
                var data = new byte[length];
                Marshal.Copy(dataPtr, data, 0, length);

                _all.MergeChangeFrom(data);
                _all.RaiseChanged();
                _all.ClearChanged();

                Console.Out.WriteLine($"MergeFrom: {length} bytes");
                return 0;
            }
            catch (Exception ex)
            {
                Console.Out.WriteLine($"MergeFrom error: {ex.Message}, stack: {ex.StackTrace}");
                return 1;
            }
        }

        [UnmanagedCallersOnly(EntryPoint = "to_string", CallConvs = new[] { typeof(CallConvCdecl) })]
        public static new IntPtr ToString()
        {
            return Marshal.StringToHGlobalAnsi(_all.ToString());
        }

        private static int _failed;

        [UnmanagedCallersOnly(EntryPoint = "test", CallConvs = new[] { typeof(CallConvCdecl) })]
        public static int Test()
        {
            try
            {
                _failed = 0;
                TestChangeWrite();
                TestPartialChange();
                TestWholeDirty();
                TestVersion();
                TestPersistChanged();
                TestPersistChangeWrite();
                if (_failed > 0)
                {
                    Console.Out.WriteLine($"Test failed: {_failed} check(s)");
                    return _failed;
                }
                Console.Out.WriteLine("Test passed");
                return 0;
            }
            catch (Exception ex)
            {
                Console.Out.WriteLine($"Test error: {ex.Message}, stack: {ex.StackTrace}");
                return -1;
            }
        }

        private static void Check(bool condition, string message)
        {
            if (!condition)
            {
                _failed++;
                Console.Out.WriteLine($"FAIL: {message}");
            }
        }

        private static void CheckEqual<T>(T expected, T actual, string message)
        {
            if (!Equals(expected, actual))
            {
                _failed++;
                Console.Out.WriteLine($"FAIL: {message}: expected={expected}, actual={actual}");
            }
        }

        private static All CreateBaseline()
        {
            var all = new All(0);
            all.Types.Int32Val = 1;
            all.Types.ItemData.Name = "before";
            all.Types.ItemData.Count = 3;
            all.Maps.Int32Int32Map[1] = 10;
            all.Maps.Int32Int32Map[2] = 20;
            all.Maps.StringDoubleMap["key1"] = 1.5;
            all.Maps.StringDoubleMap["key2"] = 2.5;
            var itemData = new ItemData();
            itemData.Id = 1;
            itemData.Name = "one";
            itemData.Count = 1;
            all.Maps.Int64ItemDataMap[1] = itemData;
            all.ClearChanged();
            return all;
        }

        private static void TestChangeWrite()
        {
            var source = CreateBaseline();
            var target = new All(0);
            target.MergeChangeFrom(source.ToByteArray());
            target.ClearChanged();

            Check(!source.CheckChanged(), "source should be clean after ClearChanged");
            CheckEqual(0, source.CalculateChangeSize(), "clean CalculateChangeSize");
            CheckEqual(0, source.ToChangeByteArray().Length, "clean ToChangeByteArray length");

            // scalar component field
            source.Types.Int32Val = 777;
            // nested component field
            source.Types.ItemData.Name = "cs_changed";
            // map add / update / delete / clear
            source.Maps.Int32Int32Map[11] = 111;
            source.Maps.Int32Int32Map[1] = 101;
            source.Maps.Int32Int32Map.Remove(2);
            source.Maps.StringDoubleMap.Clear();
            // message map new entry / partial update of existing entry
            var newItem = new ItemData();
            newItem.Id = 3;
            newItem.Name = "new_item";
            newItem.Count = 5;
            source.Maps.Int64ItemDataMap[2] = newItem;
            source.Maps.Int64ItemDataMap[1].Count = 42;

            int changeSize = source.CalculateChangeSize();
            byte[] data = source.ToChangeByteArray();
            Check(data.Length > 0, "change data should not be empty");
            CheckEqual(changeSize, data.Length, "change size should equal CalculateChangeSize");
            Check(data.Length < source.CalculateSize(), "change data should be smaller than full data");

            target.MergeChangeFrom(data);
            CheckEqual(source.ToString(), target.ToString(), "target state after applying change");

            CheckEqual(777, target.Types.Int32Val, "scalar component field");
            CheckEqual("cs_changed", target.Types.ItemData.Name, "nested component field");
            CheckEqual(3, target.Types.ItemData.Count, "untouched nested component field");
            CheckEqual(101, target.Maps.Int32Int32Map[1], "updated map entry");
            Check(!target.Maps.Int32Int32Map.ContainsKey(2), "deleted map entry");
            CheckEqual(111, target.Maps.Int32Int32Map[11], "added map entry");
            CheckEqual(0, target.Maps.StringDoubleMap.Count, "cleared map");
            CheckEqual("new_item", target.Maps.Int64ItemDataMap[2].Name, "new message map entry");
            CheckEqual(42, target.Maps.Int64ItemDataMap[1].Count, "updated message map entry");
            CheckEqual("one", target.Maps.Int64ItemDataMap[1].Name, "untouched message map entry field");

            source.ClearChanged();
            Check(!source.CheckChanged(), "source should be clean after ClearChanged");
            CheckEqual(0, source.CalculateChangeSize(), "CalculateChangeSize after ClearChanged");
            CheckEqual(0, source.ToChangeByteArray().Length, "ToChangeByteArray length after ClearChanged");
        }

        private static void TestPartialChange()
        {
            var source = CreateBaseline();
            // target has the same keys but different values in fields that source will not change
            var target = CreateBaseline();
            target.Types.Int64Val = 4242;
            target.Types.ItemData.Id = 99;
            target.Types.ItemData.Count = 77;
            target.Maps.Int32Int32Map[3] = 30;
            target.Maps.Int64ItemDataMap[1].Id = 88;
            target.ClearChanged();

            source.Types.Int32Val = 777;
            source.Types.ItemData.Name = "cs_changed";
            source.Maps.Int32Int32Map[11] = 111;
            source.Maps.Int32Int32Map[1] = 101;
            source.Maps.Int32Int32Map.Remove(2);
            source.Maps.StringDoubleMap.Clear();
            var newItem = new ItemData();
            newItem.Id = 3;
            newItem.Name = "new_item";
            newItem.Count = 5;
            source.Maps.Int64ItemDataMap[2] = newItem;
            source.Maps.Int64ItemDataMap[1].Count = 42;

            target.MergeChangeFrom(source.ToChangeByteArray());

            CheckEqual(777, target.Types.Int32Val, "changed scalar field is applied");
            CheckEqual(4242, target.Types.Int64Val, "untouched scalar field is not written");
            CheckEqual("cs_changed", target.Types.ItemData.Name, "changed nested component field is applied");
            CheckEqual(99, target.Types.ItemData.Id, "untouched nested component field is not written");
            CheckEqual(77, target.Types.ItemData.Count, "untouched nested component field is not written");
            CheckEqual(101, target.Maps.Int32Int32Map[1], "updated map entry is applied");
            Check(!target.Maps.Int32Int32Map.ContainsKey(2), "deleted map entry is applied");
            CheckEqual(111, target.Maps.Int32Int32Map[11], "added map entry is applied");
            CheckEqual(30, target.Maps.Int32Int32Map[3], "untouched map entry is not written");
            CheckEqual(0, target.Maps.StringDoubleMap.Count, "cleared map is applied");
            CheckEqual("new_item", target.Maps.Int64ItemDataMap[2].Name, "new message map entry is applied");
            CheckEqual(42, target.Maps.Int64ItemDataMap[1].Count, "updated message map entry is applied");
            CheckEqual(88, target.Maps.Int64ItemDataMap[1].Id, "untouched message map entry field is not written");
            CheckEqual("one", target.Maps.Int64ItemDataMap[1].Name, "untouched message map entry field is not written");
        }

        private static void TestPersistChanged()
        {
            var all = new All(0);
            all.ClearChanged();
            all.ClearPersistChanged();
            Check(!all.CheckChanged(), "new entity clean after ClearChanged");
            Check(!all.CheckPersistChanged(), "new entity clean after ClearPersistChanged");

            // nopersist field only marks sync changed
            all.Lists.FloatList.Add(1.5f);
            Check(all.CheckChanged(), "nopersist field marks sync changed");
            Check(!all.CheckPersistChanged(), "nopersist field does not mark persist changed");

            all.ClearChanged();
            all.ClearPersistChanged();

            // normal field marks both sync and persist changed
            all.Types.Int32Val = 1;
            Check(all.CheckChanged(), "normal field marks sync changed");
            Check(all.CheckPersistChanged(), "normal field marks persist changed");
            Check(all.Types.CheckPersistChanged(), "child component marks persist changed");

            all.ClearPersistChanged();
            Check(!all.CheckPersistChanged(), "ClearPersistChanged clears parent persist changed");
            Check(!all.Types.CheckPersistChanged(), "ClearPersistChanged clears child persist changed");
            Check(all.CheckChanged(), "ClearPersistChanged keeps sync changed");

            all.ClearChanged();
            Check(!all.CheckChanged(), "ClearChanged clears sync changed");

            // map field marks sync and persist changed
            all.Maps.Int32Int32Map[1] = 10;
            Check(all.CheckChanged(), "map field marks sync changed");
            Check(all.CheckPersistChanged(), "map field marks persist changed");
            all.ClearPersistChanged();
            Check(!all.CheckPersistChanged(), "ClearPersistChanged clears map persist changed");
            Check(all.CheckChanged(), "ClearPersistChanged keeps map sync changed");
            all.ClearChanged();
            Check(!all.CheckChanged(), "ClearChanged clears map sync changed");

            // component inside repeated message propagates changed type
            all.Lists.ItemList.Add(new ItemData());
            all.ClearChanged();
            all.ClearPersistChanged();
            all.Lists.ItemList[0].Name = "child";
            Check(all.CheckChanged(), "repeated message child marks sync changed");
            Check(all.CheckPersistChanged(), "repeated message child marks persist changed");
            Check(all.Lists.ItemList[0].CheckPersistChanged(), "repeated message child itself persist changed");
            all.ClearPersistChanged();
            Check(!all.CheckPersistChanged(), "ClearPersistChanged clears repeated message persist changed");
            Check(!all.Lists.ItemList[0].CheckPersistChanged(), "ClearPersistChanged clears repeated message child persist changed");
            Check(all.CheckChanged(), "ClearPersistChanged keeps repeated message sync changed");
            all.ClearChanged();
            Check(!all.CheckChanged(), "ClearChanged clears repeated message sync changed");
            Check(!all.Lists.ItemList[0].CheckChanged(), "ClearChanged clears repeated message child sync changed");

            // component inside map message propagates changed type
            all.Maps.Int64ItemDataMap[1] = new ItemData();
            all.ClearChanged();
            all.ClearPersistChanged();
            all.Maps.Int64ItemDataMap[1].Count = 2;
            Check(all.CheckChanged(), "map message child marks sync changed");
            Check(all.CheckPersistChanged(), "map message child marks persist changed");
            Check(all.Maps.Int64ItemDataMap[1].CheckPersistChanged(), "map message child itself persist changed");
            all.ClearPersistChanged();
            Check(!all.CheckPersistChanged(), "ClearPersistChanged clears map message persist changed");
            Check(!all.Maps.Int64ItemDataMap[1].CheckPersistChanged(), "ClearPersistChanged clears map message child persist changed");
            Check(all.CheckChanged(), "ClearPersistChanged keeps map message sync changed");
            all.ClearChanged();
            Check(!all.CheckChanged(), "ClearChanged clears map message sync changed");
            Check(!all.Maps.Int64ItemDataMap[1].CheckChanged(), "ClearChanged clears map message child sync changed");
        }

        private static void TestPersistChangeWrite()
        {
            var source = CreateBaseline();
            source.ClearPersistChanged();
            var target = new All(0);
            target.MergeChangeFrom(source.ToByteArray());
            target.ClearPersistChanged();

            // nopersist field is not written to persist change
            source.Lists.FloatList.Add(9.5f);
            CheckEqual(0, source.CalculatePersistChangeSize(), "nopersist field does not affect persist change size");
            CheckEqual(0, source.ToPersistChangeByteArray().Length, "nopersist field does not write persist change");

            // normal fields, component and maps are written
            source.Types.Int32Val = 777;
            source.Types.ItemData.Name = "persist_changed";
            source.Maps.Int32Int32Map[11] = 111;
            source.Maps.Int32Int32Map[1] = 101;
            source.Maps.Int32Int32Map.Remove(2);
            source.Maps.StringDoubleMap.Clear();
            var newItem = new ItemData();
            newItem.Id = 3;
            newItem.Name = "persist_new_item";
            newItem.Count = 5;
            source.Maps.Int64ItemDataMap[2] = newItem;
            source.Maps.Int64ItemDataMap[1].Count = 42;

            int size = source.CalculatePersistChangeSize();
            byte[] data = source.ToPersistChangeByteArray();
            Check(data.Length > 0, "persist change data should not be empty");
            CheckEqual(size, data.Length, "persist change size should equal CalculatePersistChangeSize");

            target.MergeChangeFrom(data);
            CheckEqual(777, target.Types.Int32Val, "persist changed scalar component field");
            CheckEqual("persist_changed", target.Types.ItemData.Name, "persist changed nested component field");
            CheckEqual(101, target.Maps.Int32Int32Map[1], "persist updated map entry");
            Check(!target.Maps.Int32Int32Map.ContainsKey(2), "persist deleted map entry");
            CheckEqual(111, target.Maps.Int32Int32Map[11], "persist added map entry");
            CheckEqual(0, target.Maps.StringDoubleMap.Count, "persist cleared map");
            CheckEqual("persist_new_item", target.Maps.Int64ItemDataMap[2].Name, "persist new message map entry");
            CheckEqual(42, target.Maps.Int64ItemDataMap[1].Count, "persist updated message map entry");

            source.ClearPersistChanged();
            CheckEqual(0, source.CalculatePersistChangeSize(), "persist change size after ClearPersistChanged");
            CheckEqual(0, source.ToPersistChangeByteArray().Length, "persist change data after ClearPersistChanged");
            Check(source.CheckChanged(), "ClearPersistChanged keeps sync changed");
        }

        private static void TestWholeDirty()
        {
            var all = new All(0);
            all.ClearChanged();
            Check(!all.CheckChanged(), "new entity should be clean after ClearChanged");
            Check(!all.Types.CheckChanged(), "child component should be clean after ClearChanged");

            var item = new ItemData();
            item.Id = 1;
            CheckEqual(item.CalculateSize(), item.CalculateChangeSize(), "new component writes full size");
            Check(ByteArrayEqual(item.ToByteArray(), item.ToChangeByteArray()), "new component writes full data");
        }

        private static void TestVersion()
        {
            var all = new All(0);
            CheckEqual(0UL, all.Version, "initial version");
            CheckEqual(0UL, all.PersistVersion, "initial persist version");

            all.ClearChanged();
            CheckEqual(1UL, all.Version, "ClearChanged increments version");
            CheckEqual(0UL, all.PersistVersion, "ClearChanged does not change persist version");
            all.ClearChanged();
            CheckEqual(1UL, all.Version, "clean ClearChanged does not increment version");

            all.ClearPersistChanged();
            CheckEqual(1UL, all.PersistVersion, "ClearPersistChanged increments persist version");
            all.ClearPersistChanged();
            CheckEqual(1UL, all.PersistVersion, "clean ClearPersistChanged does not increment persist version");

            CheckEqual(0UL, all.SyncVersion, "initial sync version");
            all.UpdateSyncVersion(7);
            CheckEqual(7UL, all.SyncVersion, "UpdateSyncVersion");
            CheckEqual(1UL, all.Version, "UpdateSyncVersion does not change version");
            all.Types.Int32Val = 1;
            all.ClearChanged();
            CheckEqual(2UL, all.Version, "version increments independently of sync version");
            all.Types.Int32Val = 2;
            all.ClearPersistChanged();
            CheckEqual(2UL, all.PersistVersion, "persist version increments independently of sync version");
            CheckEqual(7UL, all.SyncVersion, "clearing does not change sync version");

            var restored = new All(0);
            restored.MergeFrom(all.ToByteArray(), 11, 22);
            CheckEqual(11UL, restored.Version, "MergeFrom sets version");
            CheckEqual(22UL, restored.PersistVersion, "MergeFrom sets persist version");
            Check(!restored.CheckChanged(), "MergeFrom target is clean");
            Check(!restored.CheckPersistChanged(), "MergeFrom target persist is clean");
        }

        private static bool ByteArrayEqual(byte[] a, byte[] b)
        {
            if (a.Length != b.Length)
                return false;
            for (int i = 0; i < a.Length; i++)
            {
                if (a[i] != b[i])
                    return false;
            }
            return true;
        }
    }
}